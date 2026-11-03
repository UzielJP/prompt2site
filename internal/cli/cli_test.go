package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	t.Setenv("SELFHOST_DIR", stateDir)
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
