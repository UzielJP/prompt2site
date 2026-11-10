// Package daemon implementa el proceso de larga vida de prompt2site: una API
// HTTP local solo en 127.0.0.1 con token aleatorio, el ciclo de vida de los
// sitios (servidor + túnel + supervisor), la reconciliación al arrancar y el
// cierre limpio de los árboles de procesos.
package daemon

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"prompt2site/internal/server"
	"prompt2site/internal/state"
	"prompt2site/internal/supervisor"
	"prompt2site/internal/tunnel"
)

// Options configura el demonio (tests inyectan fábricas falsas).
type Options struct {
	TunnelFactory func(mode string) (tunnel.Tunnel, error) // nil => túneles reales
	ProbePublic   func(ctx context.Context, url string) bool
	SupervisorCfg supervisor.Config // cero => DefaultConfig
}

// Daemon es el proceso de larga vida.
type Daemon struct {
	opts     Options
	stateDir string
	token    string
	port     int
	pid      int
	http     *http.Server

	mu    sync.Mutex
	st    *state.File
	sites map[string]*site
	logs  *logStore

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// site es un sitio en ejecución dentro del demonio.
type site struct {
	mu         sync.Mutex
	cfg        state.Site
	releaseDir string
	serverCfg  server.SiteConfig
	srv        *server.Server
	sup        *supervisor.Site
	supCancel  context.CancelFunc
	tunCancel  context.CancelFunc
}

// daemonInfo se persiste en <estado>/daemon.json para que la CLI conecte.
type daemonInfo struct {
	PID   int    `json:"pid"`
	Port  int    `json:"port"`
	Token string `json:"token"`
}

// New prepara el demonio. Si ya hay uno vivo (daemon.json responde), falla.
func New(opts Options) (*Daemon, error) {
	stateDir, err := state.Dir()
	if err != nil {
		return nil, err
	}
	if err := state.Ensure(stateDir); err != nil {
		return nil, err
	}
	if info, err := loadDaemonInfo(stateDir); err == nil && info.alive() {
		return nil, fmt.Errorf("ya hay un demonio corriendo (pid %d, puerto %d)", info.PID, info.Port)
	}

	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	cfg := opts.SupervisorCfg
	if cfg.CheckInterval <= 0 {
		cfg = supervisor.DefaultConfig()
	}
	d := &Daemon{
		opts:     opts,
		stateDir: stateDir,
		token:    hex.EncodeToString(buf),
		pid:      os.Getpid(),
		sites:    make(map[string]*site),
		logs:     newLogStore(filepath.Join(stateDir, "logs"), 500),
	}
	d.opts.SupervisorCfg = cfg
	return d, nil
}

// Run escucha, reconcilia el estado y sirve la API hasta que ctx se cancele.
func (d *Daemon) Run(ctx context.Context) error {
	d.ctx, d.cancel = context.WithCancel(ctx)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("daemon: listen: %w", err)
	}
	d.port = ln.Addr().(*net.TCPAddr).Port
	if err := d.writeDaemonInfo(); err != nil {
		ln.Close()
		return err
	}
	defer d.removeDaemonInfo()

	st, err := state.Load()
	if err != nil {
		ln.Close()
		return err
	}
	d.st = st

	d.reconcile()
	d.logs.add("", "demonio iniciado (pid "+strconv.Itoa(d.pid)+")")

	d.http = &http.Server{
		Handler:           d.api(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- d.http.Serve(ln) }()
	d.logf("daemon escuchando en 127.0.0.1:%d", d.port)

	select {
	case <-ctx.Done():
	case err := <-serveErr:
		return fmt.Errorf("daemon: servidor HTTP: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	d.http.Shutdown(shutdownCtx)
	d.stopAll()
	d.wg.Wait()
	if err := d.st.Save(); err != nil {
		d.logf("error guardando state.json: %v", err)
	}
	d.logs.add("", "demonio detenido")
	return nil
}

// reconcile mata huérfanos (túneles por PID, árbol completo) y relanza los
// sitios que estaban corriendo (PLAN.md, sección 7).
func (d *Daemon) reconcile() {
	for i := range d.st.Sites {
		s := &d.st.Sites[i]
		if s.TunnelPID > 0 {
			if p, err := os.FindProcess(s.TunnelPID); err == nil {
				tunnel.KillTree(p)
			}
			s.TunnelPID = 0
		}
		if s.Status != "running" {
			continue
		}
		d.logs.add(s.Name, "reconciliación: relanzando sitio")
		if err := d.startSite(*s); err != nil {
			d.logs.add(s.Name, "reconciliación: "+err.Error())
			s.Status = "stopped"
			s.PublicURL = ""
		}
	}
	if err := d.st.Save(); err != nil {
		d.logf("error guardando state.json: %v", err)
	}
}

// startSite levanta servidor + túnel + supervisor para un sitio.
func (d *Daemon) startSite(cfg state.Site) error {
	d.mu.Lock()
	if _, exists := d.sites[cfg.Name]; exists {
		d.mu.Unlock()
		return nil
	}
	d.mu.Unlock()

	releaseDir := filepath.Join(d.stateDir, "releases", cfg.Name, "current")
	if fi, err := os.Stat(releaseDir); err != nil || !fi.IsDir() {
		return fmt.Errorf("no hay release para %q (volvé a publicar)", cfg.Name)
	}
	if cfg.Port == 0 {
		p, err := freePort()
		if err != nil {
			return err
		}
		cfg.Port = p
		d.st.Upsert(cfg)
		d.st.Save()
	}
	serverCfg, err := loadSiteConfig(cfg.SiteDir)
	if err != nil {
		return err
	}

	st := &site{
		cfg:        cfg,
		releaseDir: releaseDir,
		serverCfg:  serverCfg,
	}
	if err := st.restartServer(); err != nil {
		return err
	}
	if len(cfg.Modes) == 0 {
		cfg.Modes = defaultModes(cfg.Mode)
	}
	st.cfg.Modes = cfg.Modes

	st.sup = supervisor.New(cfg.Name, cfg.Port, cfg.Modes, d.opts.SupervisorCfg, &supervisor.Site{
		LocalOK:       probeLocal(cfg.Port),
		PublicOK:      d.probePublic(),
		RestartServer: st.restartServer,
		StartTunnel:   d.makeStartTunnel(st),
		StopTunnel:    st.stopTunnel,
		OnURL: func(url string) {
			d.mu.Lock()
			d.st.Upsert(d.updateSite(st, url))
			d.st.Save()
			d.mu.Unlock()
			d.logs.add(cfg.Name, "URL pública: "+url)
		},
		OnPID: func(pid int) {
			d.mu.Lock()
			updated := d.currentSite(cfg.Name)
			if updated.TunnelPID != pid {
				updated.TunnelPID = pid
				d.st.Upsert(updated)
				d.st.Save()
			}
			d.mu.Unlock()
		},
		OnRecovered: func() {
			d.mu.Lock()
			updated := d.currentSite(cfg.Name)
			updated.LastRecovery = time.Now().Format(time.RFC3339)
			d.st.Upsert(updated)
			d.st.Save()
			d.mu.Unlock()
		},
		Log: func(format string, args ...any) {
			d.logs.add(cfg.Name, fmt.Sprintf(format, args...))
		},
	})

	d.mu.Lock()
	d.sites[cfg.Name] = st
	d.mu.Unlock()

	supCtx, supCancel := context.WithCancel(d.ctx)
	st.supCancel = supCancel
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		st.sup.Run(supCtx)
	}()
	return nil
}

func (d *Daemon) makeStartTunnel(st *site) func(ctx context.Context, mode string) (<-chan tunnel.Event, error) {
	return func(ctx context.Context, mode string) (<-chan tunnel.Event, error) {
		t, err := d.tunnelFor(st, mode)
		if err != nil {
			return nil, err
		}
		events := make(chan tunnel.Event, 16)
		tunCtx, tunCancel := context.WithCancel(ctx)
		st.mu.Lock()
		if st.tunCancel != nil {
			st.tunCancel()
		}
		st.tunCancel = tunCancel
		st.mu.Unlock()

		d.wg.Add(1)
		go func() {
			defer d.wg.Done()
			err := t.Run(tunCtx, st.cfg.Port, events)
			if err != nil && tunCtx.Err() == nil {
				d.logs.add(st.cfg.Name, "túnel "+mode+": "+err.Error())
			}
		}()
		return events, nil
	}
}

// tunnelFor construye el túnel del modo pedido (named lee token y URL del
// estado del sitio; el token nunca se loguea).
func (d *Daemon) tunnelFor(st *site, mode string) (tunnel.Tunnel, error) {
	if d.opts.TunnelFactory != nil {
		return d.opts.TunnelFactory(mode)
	}
	switch mode {
	case "quick":
		return &tunnel.Quick{}, nil
	case "named":
		if st.cfg.TunnelToken == "" {
			return nil, fmt.Errorf("named: falta el token (publicá con --tunnel-token)")
		}
		if st.cfg.PublicURL == "" {
			return nil, fmt.Errorf("named: falta la URL pública (--public-url)")
		}
		return &tunnel.Named{Token: st.cfg.TunnelToken, PublicURL: st.cfg.PublicURL}, nil
	case "ssh":
		return &tunnel.SSH{}, nil
	}
	return nil, fmt.Errorf("modo de túnel desconocido: %s", mode)
}

func (d *Daemon) probePublic() func(ctx context.Context, url string) bool {
	if d.opts.ProbePublic != nil {
		return d.opts.ProbePublic
	}
	client := &http.Client{Timeout: 8 * time.Second}
	return func(ctx context.Context, url string) bool {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return false
		}
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode < 500
	}
}

func probeLocal(port int) func(ctx context.Context, p int) bool {
	client := &http.Client{Timeout: 3 * time.Second}
	base := fmt.Sprintf("http://127.0.0.1:%d/", port)
	return func(ctx context.Context, p int) bool {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base, nil)
		if err != nil {
			return false
		}
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode < 500
	}
}

// stopSite detiene un sitio y lo marca como stopped en el estado.
func (d *Daemon) stopSite(name string) error {
	d.stopRuntime(name)
	d.mu.Lock()
	defer d.mu.Unlock()
	updated := d.currentSite(name)
	updated.Status = "stopped"
	updated.PublicURL = ""
	updated.TunnelPID = 0
	d.st.Upsert(updated)
	return d.st.Save()
}

// stopRuntime detiene el sitio en memoria sin cambiar su estado persistido
// (para el cierre del demonio: así los sitios vuelven en la reconciliación).
func (d *Daemon) stopRuntime(name string) {
	d.mu.Lock()
	st, exists := d.sites[name]
	delete(d.sites, name)
	d.mu.Unlock()
	if exists {
		st.stop()
	}
}

// stopAll detiene todos los sitios en ejecución (sin marcarlos stopped).
func (d *Daemon) stopAll() {
	d.mu.Lock()
	names := make([]string, 0, len(d.sites))
	for name := range d.sites {
		names = append(names, name)
	}
	d.mu.Unlock()
	for _, name := range names {
		d.stopRuntime(name)
	}
}

// stop detiene túnel, supervisor y servidor del sitio.
func (st *site) stop() {
	if st.supCancel != nil {
		st.supCancel()
	}
	st.stopTunnel()
	st.mu.Lock()
	srv := st.srv
	st.srv = nil
	st.mu.Unlock()
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		srv.Shutdown(ctx)
		cancel()
	}
}

func (st *site) stopTunnel() {
	st.mu.Lock()
	cancel := st.tunCancel
	st.tunCancel = nil
	st.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// restartServer reinicia el servidor local (mismo puerto, misma release).
func (st *site) restartServer() error {
	st.mu.Lock()
	old := st.srv
	addr := fmt.Sprintf("127.0.0.1:%d", st.cfg.Port)
	srv, err := server.New(server.Options{Root: st.releaseDir, Addr: addr, SiteConfig: st.serverCfg})
	if err != nil {
		st.mu.Unlock()
		return err
	}
	st.srv = srv
	st.mu.Unlock()

	if old != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		old.Shutdown(ctx)
		cancel()
	}
	go func() {
		if err := srv.Serve(); err != nil && err != http.ErrServerClosed {
			// El supervisor reintentará vía LocalOK.
		}
	}()
	return nil
}

// updateSite copia la URL pública nueva al estado (el llamador tiene d.mu).
func (d *Daemon) updateSite(st *site, url string) state.Site {
	updated := d.currentSite(st.cfg.Name)
	updated.PublicURL = url
	st.mu.Lock()
	st.cfg.PublicURL = url
	st.mu.Unlock()
	return updated
}

func (d *Daemon) currentSite(name string) state.Site {
	s, ok := d.st.Get(name)
	if !ok {
		return state.Site{Name: name}
	}
	return s
}

func loadSiteConfig(siteDir string) (server.SiteConfig, error) {
	p := filepath.Join(siteDir, ".prompt2site.json")
	if _, err := os.Stat(p); err != nil {
		if os.IsNotExist(err) {
			return server.SiteConfig{}, nil
		}
		return server.SiteConfig{}, err
	}
	return server.LoadSiteConfig(p)
}

// defaultModes deriva el orden de respaldo según el modo principal.
func defaultModes(mode string) []string {
	switch mode {
	case "named":
		return []string{"named", "ssh"}
	case "ssh":
		return []string{"ssh"}
	default:
		return []string{"quick", "ssh"}
	}
}

func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// ---- daemon.json ----

func (d *Daemon) daemonFilePath() string {
	return filepath.Join(d.stateDir, "daemon.json")
}

func (d *Daemon) writeDaemonInfo() error {
	info := daemonInfo{PID: d.pid, Port: d.port, Token: d.token}
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(d.stateDir, "daemon-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	tmp.Chmod(0o600)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	if err := os.Remove(d.daemonFilePath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Rename(tmpName, d.daemonFilePath())
}

func (d *Daemon) removeDaemonInfo() {
	os.Remove(d.daemonFilePath())
}

func loadDaemonInfo(stateDir string) (*daemonInfo, error) {
	data, err := os.ReadFile(filepath.Join(stateDir, "daemon.json"))
	if err != nil {
		return nil, err
	}
	var info daemonInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// alive verifica que el demonio registrado responda con el token.
func (info *daemonInfo) alive() bool {
	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/health", info.Port), nil)
	if err != nil {
		return false
	}
	req.Header.Set("X-Prompt2site-Token", info.Token)
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (d *Daemon) logf(format string, args ...any) {
	d.logs.add("", fmt.Sprintf(format, args...))
}
