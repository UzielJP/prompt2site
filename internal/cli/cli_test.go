package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"prompt2site/internal/daemon"
	"prompt2site/internal/tunnel"
)

// newProject crea <dir>/proyecto/site con un index.html.
func newProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	site := filepath.Join(dir, "proyecto", "site")
	if err := os.MkdirAll(site, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(site, "index.html"), []byte("<h1>hola</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "proyecto")
}

func runCLI(t *testing.T, stateDir string, args ...string) (int, string, string) {
	t.Helper()
	t.Setenv("PROMPT2SITE_DIR", stateDir)
	var out, errB bytes.Buffer
	code := Run(args, &out, &errB)
	return code, out.String(), errB.String()
}

func TestPublishNeedsConfirmation(t *testing.T) {
	proj := newProject(t)
	code, out, _ := runCLI(t, t.TempDir(), "publish", proj)
	if code != ExitNeedConfirm {
		t.Fatalf("code = %d, esperaba %d", code, ExitNeedConfirm)
	}
	if !strings.Contains(out, "Archivos: 1") {
		t.Errorf("el resumen no muestra los archivos: %q", out)
	}
}

func TestPublishBlockedBySecrets(t *testing.T) {
	proj := newProject(t)
	if err := os.WriteFile(filepath.Join(proj, "site", "app.js"), []byte(`const key = "sk-abcdefghijklmnopqrstuvwx"`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCLI(t, t.TempDir(), "publish", proj, "--yes")
	if code != ExitError {
		t.Fatalf("code = %d, esperaba %d", code, ExitError)
	}
	if !strings.Contains(errOut, "secretos") {
		t.Errorf("stderr no menciona el escáner: %q", errOut)
	}
	// Con --allow-secrets pero sin --yes => código 2.
	code, _, _ = runCLI(t, t.TempDir(), "publish", proj, "--allow-secrets")
	if code != ExitNeedConfirm {
		t.Fatalf("code = %d, esperaba %d", code, ExitNeedConfirm)
	}
}

func TestPublishMissingSite(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := runCLI(t, t.TempDir(), "publish", dir, "--yes")
	if code != ExitError {
		t.Fatalf("code = %d, esperaba %d", code, ExitError)
	}
	if !strings.Contains(errOut, "site") {
		t.Errorf("stderr no explica el problema: %q", errOut)
	}
}

func TestPublishJSONSummary(t *testing.T) {
	proj := newProject(t)
	code, out, _ := runCLI(t, t.TempDir(), "publish", proj, "--json")
	if code != ExitNeedConfirm {
		t.Fatalf("code = %d, esperaba %d", code, ExitNeedConfirm)
	}
	if !strings.Contains(out, `"site"`) || !strings.Contains(out, `"files"`) {
		t.Errorf("el resumen JSON no tiene los campos esperados: %q", out)
	}
}

func TestUnknownCommand(t *testing.T) {
	code, _, _ := runCLI(t, t.TempDir(), "noexiste")
	if code != ExitError {
		t.Fatalf("code = %d, esperaba %d", code, ExitError)
	}
}

func TestInspectCommand(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "doom.wasm"), []byte("\x00asm\x01\x00\x00\x00"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI(t, t.TempDir(), "inspect", dir, "--json")
	if code != ExitOK {
		t.Fatalf("inspect = %d (stderr: %s)", code, errOut)
	}
	if !strings.Contains(out, `"suggestedTemplate": "wasm-games"`) {
		t.Errorf("salida JSON inesperada: %s", out)
	}
}

func TestScaffoldAndPublishFlow(t *testing.T) {
	stateDir := startCLITestDaemon(t)
	dir := t.TempDir()
	for _, name := range []string{"g1.wasm", "g2.wasm", "g3.wasm", "g4.wasm", "g5.wasm"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("\x00asm\x01\x00\x00\x00"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	code, out, errOut := runCLI(t, stateDir, "scaffold", dir, "--json")
	if code != ExitOK {
		t.Fatalf("scaffold = %d (stderr: %s)", code, errOut)
	}
	if !strings.Contains(out, `"template": "wasm-games"`) {
		t.Errorf("scaffold no usó wasm-games: %s", out)
	}

	// publish sin --yes => código 2
	code, _, _ = runCLI(t, stateDir, "publish", dir, "--name", "test-wasm")
	if code != ExitNeedConfirm {
		t.Fatalf("publish sin --yes = %d, esperaba %d", code, ExitNeedConfirm)
	}

	// publish con --yes => código 0
	code, out, errOut = runCLI(t, stateDir, "publish", dir, "--name", "test-wasm", "--yes", "--json")
	if code != ExitOK {
		t.Fatalf("publish con --yes = %d (stderr: %s)", code, errOut)
	}
	if !strings.Contains(out, "http://public.test") {
		t.Errorf("publish no devolvió URL pública: %s", out)
	}
}

// cliFakeTunnel es el túnel simulado para los tests de integración de la CLI.
type cliFakeTunnel struct {
	mode string
}

func (f *cliFakeTunnel) Mode() string { return f.mode }
func (f *cliFakeTunnel) Run(ctx context.Context, port int, events chan<- tunnel.Event) error {
	select {
	case events <- tunnel.Event{Type: tunnel.EventURLReady, URL: "http://public.test", PID: 4242}:
	case <-ctx.Done():
		return ctx.Err()
	}
	<-ctx.Done()
	return ctx.Err()
}

// startCLITestDaemon levanta un demonio en proceso con túnel falso y deja
// daemon.json listo para que la CLI lo encuentre.
func startCLITestDaemon(t *testing.T) string {
	t.Helper()
	stateDir := t.TempDir()
	t.Setenv("PROMPT2SITE_DIR", stateDir)
	d, err := daemon.New(daemon.Options{
		TunnelFactory: func(mode string) (tunnel.Tunnel, error) { return &cliFakeTunnel{mode: mode}, nil },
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
		<-done
	})
	deadline := time.Now().Add(10 * time.Second)
	for {
		if info, err := loadDaemonInfo(); err == nil && info.alive() {
			return stateDir
		}
		if time.Now().After(deadline) {
			t.Fatal("el demonio no arrancó")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestPublishStatusLogsStopViaCLI: flujo completo a través de la CLI.
func TestPublishStatusLogsStopViaCLI(t *testing.T) {
	stateDir := startCLITestDaemon(t)
	proj := newProject(t)

	code, out, _ := runCLI(t, stateDir, "publish", proj)
	if code != ExitNeedConfirm {
		t.Fatalf("publish sin --yes = %d, esperaba %d", code, ExitNeedConfirm)
	}

	code, out, errOut := runCLI(t, stateDir, "publish", proj, "--yes", "--json")
	if code != ExitOK {
		t.Fatalf("publish --yes = %d (stderr: %s)", code, errOut)
	}
	if !strings.Contains(out, "http://public.test") {
		t.Errorf("publish no muestra la URL pública: %q", out)
	}

	code, out, _ = runCLI(t, stateDir, "status")
	if code != ExitOK || !strings.Contains(out, "proyecto") || !strings.Contains(out, "online") {
		t.Errorf("status = %d: %q", code, out)
	}

	code, out, _ = runCLI(t, stateDir, "logs", "proyecto")
	if code != ExitOK || !strings.Contains(out, "publicado") {
		t.Errorf("logs = %d: %q", code, out)
	}

	code, out, _ = runCLI(t, stateDir, "stop", "proyecto")
	if code != ExitOK || !strings.Contains(out, "Detenido") {
		t.Errorf("stop = %d: %q", code, out)
	}

	code, out, _ = runCLI(t, stateDir, "status")
	if code != ExitOK || !strings.Contains(out, "stopped") {
		t.Errorf("status tras stop = %d: %q", code, out)
	}
}
