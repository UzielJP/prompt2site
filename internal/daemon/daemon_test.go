package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"prompt2site/internal/state"
	"prompt2site/internal/tunnel"
)

// fakeTunnel emite la URL y queda vivo hasta que se cancele el contexto.
type fakeTunnel struct {
	mode string
}

func (f *fakeTunnel) Mode() string { return f.mode }
func (f *fakeTunnel) Run(ctx context.Context, port int, events chan<- tunnel.Event) error {
	for _, typ := range []tunnel.EventType{tunnel.EventURLReady, tunnel.EventReady} {
		select {
		case events <- tunnel.Event{Type: typ, URL: "http://public.test", PID: 4242}:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	<-ctx.Done()
	return ctx.Err()
}

func startTestDaemon(t *testing.T, stateDir string) *Daemon {
	t.Helper()
	t.Setenv("PROMPT2SITE_DIR", stateDir)
	d, err := New(Options{
		TunnelFactory: func(mode string) (tunnel.Tunnel, error) { return &fakeTunnel{mode: mode}, nil },
		ProbePublic:   func(ctx context.Context, url string) bool { return url == "http://public.test" },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = d.Run(ctx); close(done) }()
	t.Cleanup(func() {
		cancel()
		<-done // esperar el cierre completo antes de limpiar el TempDir
	})
	deadline := time.Now().Add(10 * time.Second)
	for {
		info, err := loadDaemonInfo(stateDir)
		if err == nil && info.alive() {
			return d
		}
		if time.Now().After(deadline) {
			t.Fatal("el demonio no arrancó")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// doAPI llama a la API del demonio con su token.
func doAPI(t *testing.T, d *Daemon, method, path string, body, out any) (int, []byte) {
	t.Helper()
	info, err := loadDaemonInfo(d.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, fmt.Sprintf("http://127.0.0.1:%d%s", info.Port, path), rd)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Prompt2site-Token", info.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if out != nil && len(data) > 0 {
		json.Unmarshal(data, out)
	}
	return res.StatusCode, data
}

func makeSiteDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	site := filepath.Join(dir, "site")
	if err := os.MkdirAll(site, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(site, "index.html"), []byte("<h1>hola</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	return site
}

type publishResp struct {
	Site     string `json:"site"`
	Mode     string `json:"mode"`
	LocalURL string `json:"localUrl"`
}

type statusResp struct {
	Sites []siteStatus `json:"sites"`
}

// waitStatus consulta /status hasta que cond se cumpla para algún sitio.
func waitStatus(t *testing.T, d *Daemon, cond func(siteStatus) bool) siteStatus {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var st statusResp
		doAPI(t, d, "GET", "/status", nil, &st)
		for _, s := range st.Sites {
			if cond(s) {
				return s
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("condición no alcanzada: %+v", st.Sites)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestPublishStatusStop(t *testing.T) {
	stateDir := t.TempDir()
	d := startTestDaemon(t, stateDir)
	siteDir := makeSiteDir(t)

	code, data := doAPI(t, d, "POST", "/publish", publishRequest{
		Name:    "demo",
		Folder:  filepath.Dir(siteDir),
		SiteDir: siteDir,
		Mode:    "quick",
	}, &publishResp{})
	if code != 200 {
		t.Fatalf("publish = %d: %s", code, data)
	}

	// El sitio responde en local y el túnel queda listo.
	s := waitStatus(t, d, func(s siteStatus) bool {
		return s.Name == "demo" && s.Status == "running" && s.PublicURL == "http://public.test" && s.Healthy
	})
	res, err := http.Get(s.LocalURL + "/")
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("GET local = %v %v", res, err)
	}
	res.Body.Close()

	// Los logs registran la publicación.
	var logs struct {
		Events []logEntry `json:"events"`
	}
	doAPI(t, d, "GET", "/logs?name=demo", nil, &logs)
	if len(logs.Events) == 0 {
		t.Fatal("sin eventos en los logs")
	}

	// Stop: el sitio queda detenido.
	code, _ = doAPI(t, d, "POST", "/stop", map[string]any{"name": "demo"}, nil)
	if code != 200 {
		t.Fatalf("stop = %d", code)
	}
	var st statusResp
	doAPI(t, d, "GET", "/status", nil, &st)
	if len(st.Sites) != 1 || st.Sites[0].Status != "stopped" {
		t.Fatalf("status tras stop = %+v", st.Sites)
	}
}

func TestPublishSecretsBlocked(t *testing.T) {
	stateDir := t.TempDir()
	d := startTestDaemon(t, stateDir)
	siteDir := makeSiteDir(t)
	if err := os.WriteFile(filepath.Join(siteDir, "app.js"), []byte(`const k = "sk-abcdefghijklmnopqrstuvwx"`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, data := doAPI(t, d, "POST", "/publish", publishRequest{
		Name:    "demo",
		SiteDir: siteDir,
		Mode:    "quick",
	}, nil)
	if code != 400 {
		t.Fatalf("publish = %d: %s", code, data)
	}
	var errBody struct {
		Error    string           `json:"error"`
		Findings []releaseFinding `json:"findings"`
	}
	if err := json.Unmarshal(data, &errBody); err != nil {
		t.Fatal(err)
	}
	if errBody.Error != "secretos encontrados" || len(errBody.Findings) == 0 {
		t.Fatalf("respuesta = %s", data)
	}
}

type releaseFinding struct {
	File    string `json:"file"`
	Pattern string `json:"pattern"`
}

func TestReconcileRelaunches(t *testing.T) {
	stateDir := t.TempDir()
	t.Setenv("PROMPT2SITE_DIR", stateDir)
	siteDir := makeSiteDir(t)

	// Preparamos el estado como si un demonio anterior hubiera muerto con el
	// sitio corriendo y un túnel huérfano.
	if err := os.MkdirAll(filepath.Join(stateDir, "releases", "demo", "current"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "releases", "demo", "current", "index.html"), []byte("<h1>viejo</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := state.Load()
	if err != nil {
		t.Fatal(err)
	}
	port, err := freePort()
	if err != nil {
		t.Fatal(err)
	}
	f.Upsert(state.Site{
		Name: "demo", SiteDir: siteDir, Mode: "quick", Port: port,
		Status: "running", TunnelPID: 999999,
	})
	if err := f.Save(); err != nil {
		t.Fatal(err)
	}

	d := startTestDaemon(t, stateDir)
	s := waitStatus(t, d, func(s siteStatus) bool {
		return s.Name == "demo" && s.Status == "running" && s.PublicURL == "http://public.test"
	})
	if s.Name == "" {
		t.Fatal("sitio no relanzado")
	}
}

func TestSecondDaemonRefused(t *testing.T) {
	stateDir := t.TempDir()
	startTestDaemon(t, stateDir)
	if _, err := New(Options{}); err == nil {
		t.Fatal("un segundo demonio debería ser rechazado")
	}
}

func TestUnauthorized(t *testing.T) {
	stateDir := t.TempDir()
	d := startTestDaemon(t, stateDir)
	info, err := loadDaemonInfo(d.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", fmt.Sprintf("http://127.0.0.1:%d/status", info.Port), nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("sin token = %d, esperaba 401", res.StatusCode)
	}
}
