package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// defaultMaxConns es el límite de conexiones simultáneas por defecto.
const defaultMaxConns = 128

// Options configura el servidor estático.
type Options struct {
	Root       string     // directorio de la release a servir
	Addr       string     // solo loopback, formato host:puerto
	SiteConfig SiteConfig // .prompt2site.json ya parseado (cero si no existe)
	MaxConns   int        // 0 => defaultMaxConns

	ReadHeaderTimeout time.Duration // 0 => 5 s
	ReadTimeout       time.Duration // 0 => 10 s
	WriteTimeout      time.Duration // 0 => 120 s
	IdleTimeout       time.Duration // 0 => 60 s
}

// Server sirve una release estática solo en loopback.
type Server struct {
	opts     Options
	root     string // raíz absoluta con symlinks resueltos
	handler  http.Handler
	http     *http.Server
	ln       net.Listener
	maxConns int
}

// New valida las opciones y prepara el handler.
func New(opts Options) (*Server, error) {
	if opts.Root == "" {
		return nil, errors.New("server: Root es obligatorio")
	}
	if opts.Addr == "" {
		return nil, errors.New("server: Addr es obligatorio")
	}
	host, _, err := net.SplitHostPort(opts.Addr)
	if err != nil {
		return nil, fmt.Errorf("server: Addr inválida %q: %w", opts.Addr, err)
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return nil, fmt.Errorf("server: solo se permite loopback (127.0.0.1), recibido %q", host)
	}

	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, fmt.Errorf("server: root: %w", err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("server: root no resoluble: %w", err)
	}
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("server: root no es un directorio: %s", root)
	}

	maxConns := opts.MaxConns
	if maxConns <= 0 {
		maxConns = defaultMaxConns
	}

	s := &Server{opts: opts, root: root, maxConns: maxConns}
	s.handler = &staticHandler{s: s}
	s.http = &http.Server{
		Handler:           s.handler,
		ReadHeaderTimeout: pick(opts.ReadHeaderTimeout, 5*time.Second),
		ReadTimeout:       pick(opts.ReadTimeout, 10*time.Second),
		WriteTimeout:      pick(opts.WriteTimeout, 120*time.Second),
		IdleTimeout:       pick(opts.IdleTimeout, 60*time.Second),
		MaxHeaderBytes:    1 << 20,
	}
	return s, nil
}

func pick(v, def time.Duration) time.Duration {
	if v > 0 {
		return v
	}
	return def
}

// Handler expone el handler (para tests).
func (s *Server) Handler() http.Handler { return s.handler }

// Serve escucha en Addr y sirve hasta que Shutdown cierre el servidor.
func (s *Server) Serve() error {
	ln, err := net.Listen("tcp", s.opts.Addr)
	if err != nil {
		return fmt.Errorf("server: listen: %w", err)
	}
	s.ln = ln
	return s.http.Serve(&limitedListener{Listener: ln, sem: make(chan struct{}, s.maxConns)})
}

// Addr devuelve la dirección real en la que escucha (útil con puerto 0).
func (s *Server) Addr() string {
	if s.ln != nil {
		return s.ln.Addr().String()
	}
	return s.opts.Addr
}

// Shutdown cierra el servidor de forma ordenada.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

// staticHandler implementa la lógica de servido: GET/HEAD, anti traversal,
// anti symlinks, SPA, cleanUrls, ETag y Range.
type staticHandler struct {
	s *Server
}

func (h *staticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	h.servePath(w, r)
}

func (h *staticHandler) servePath(w http.ResponseWriter, r *http.Request) {
	cfg := h.s.opts.SiteConfig
	upath := r.URL.Path
	if upath == "" {
		upath = "/"
	}

	// Anti traversal y dotfiles: se inspeccionan los segmentos ya
	// decodificados (net/http decodifica %2e%2e -> ..). Nunca se sirven
	// archivos ocultos, lo que también excluye .prompt2site.json.
	if strings.ContainsRune(upath, 0) || strings.Contains(upath, "\\") {
		h.notFound(w)
		return
	}
	for _, seg := range strings.Split(upath, "/") {
		if seg == ".." || (strings.HasPrefix(seg, ".") && seg != ".") {
			h.notFound(w)
			return
		}
	}

	clean := path.Clean(upath)
	if !strings.HasPrefix(clean, "/") {
		clean = "/" + clean
	}
	rel := strings.TrimPrefix(clean, "/")
	full := filepath.Join(h.s.root, filepath.FromSlash(rel))

	if h.serveFile(w, r, full) {
		return
	}
	// cleanUrls: /about -> about.html
	if cfg.CleanURLs && h.serveFile(w, r, full+".html") {
		return
	}

	// ¿Es un directorio con index.html?
	if fi, err := os.Stat(full); err == nil && fi.IsDir() {
		index := filepath.Join(full, "index.html")
		if _, ok := h.resolve(index); ok {
			if !strings.HasSuffix(upath, "/") {
				target := upath + "/"
				if r.URL.RawQuery != "" {
					target += "?" + r.URL.RawQuery
				}
				http.Redirect(w, r, target, http.StatusMovedPermanently)
				return
			}
			if h.serveFile(w, r, index) {
				return
			}
		}
	}

	// SPA: cualquier ruta que no resuelve a un archivo cae en index.html.
	if cfg.SPA && h.serveFile(w, r, filepath.Join(h.s.root, "index.html")) {
		return
	}
	h.notFound(w)
}

// serveFile intenta servir un archivo; devuelve false si no existe o no es
// un archivo regular seguro.
func (h *staticHandler) serveFile(w http.ResponseWriter, r *http.Request, file string) bool {
	resolved, ok := h.resolve(file)
	if !ok {
		return false
	}
	fi, err := os.Stat(resolved)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	f, err := os.Open(resolved)
	if err != nil {
		return false
	}
	defer f.Close()

	w.Header().Set("Content-Type", contentTypeFor(resolved))
	for name, value := range h.s.opts.SiteConfig.Headers {
		w.Header().Set(name, value)
	}
	etag := fmt.Sprintf(`"%x-%x"`, fi.ModTime().Unix(), fi.Size())
	w.Header().Set("ETag", etag)

	if inm := r.Header.Get("If-None-Match"); inm != "" && etagMatches(inm, etag) {
		w.WriteHeader(http.StatusNotModified)
		return true
	}
	// ServeContent maneja Range (206/416), If-Modified-Since, HEAD y
	// Content-Length, respetando el Content-Type ya fijado.
	http.ServeContent(w, r, filepath.Base(resolved), fi.ModTime(), f)
	return true
}

// resolve evalúa symlinks y verifica que el resultado quede dentro de la
// raíz (EvalSymlinks + verificación de prefijo; PLAN.md, sección 8).
func (h *staticHandler) resolve(p string) (string, bool) {
	rp, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", false
	}
	if rp == h.s.root {
		return rp, true
	}
	if strings.HasPrefix(rp, h.s.root+string(os.PathSeparator)) {
		return rp, true
	}
	return "", false
}

func (h *staticHandler) notFound(w http.ResponseWriter) {
	http.Error(w, "not found", http.StatusNotFound)
}

// etagMatches compara If-None-Match (listas, prefijos W/ y comodín *).
func etagMatches(header, etag string) bool {
	for _, part := range strings.Split(header, ",") {
		p := strings.TrimPrefix(strings.TrimSpace(part), "W/")
		if p == "*" || p == etag {
			return true
		}
	}
	return false
}

// limitedListener limita las conexiones simultáneas con backpressure: si se
// alcanza el tope, Accept espera a que se libere un slot.
type limitedListener struct {
	net.Listener
	sem chan struct{}
}

func (l *limitedListener) Accept() (net.Conn, error) {
	l.sem <- struct{}{}
	c, err := l.Listener.Accept()
	if err != nil {
		<-l.sem
		return nil, err
	}
	return &limitedConn{Conn: c, release: func() { <-l.sem }}, nil
}

// limitedConn libera el slot de conexión al cerrarse.
type limitedConn struct {
	net.Conn
	once    sync.Once
	release func()
}

func (c *limitedConn) Close() error {
	c.once.Do(c.release)
	return c.Conn.Close()
}
