package release

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"prompt2site/internal/server"
)

// makeSource crea una carpeta site/ de prueba con archivos permitidos y
// archivos que deben quedar excluidos.
func makeSource(t *testing.T) string {
	t.Helper()
	src := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(src, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.html", "<h1>hola</h1>")
	write("app.js", "console.log(1)")
	write("node_modules/pkg/index.js", "secreto-node")
	write(".git/config", "[core]")
	write(".env", "TOKEN=abc12345678")
	write(".hidden.txt", "oculto")
	write(".prompt2site.json", `{"spa":true}`)
	write("big.bin", strings.Repeat("x", 4096))
	return src
}

func newStore(t *testing.T) *Store {
	t.Helper()
	return &Store{Dir: filepath.Join(t.TempDir(), "releases", "demo")}
}

func TestPublishExclusions(t *testing.T) {
	src := makeSource(t)
	st := newStore(t)
	sum, err := st.Publish(src, Options{MaxFileSize: 1024})
	if err != nil {
		t.Fatal(err)
	}
	if sum.Files != 2 {
		t.Fatalf("Files = %d, esperaba 2 (index.html y app.js)", sum.Files)
	}
	got := map[string]bool{}
	filepath.Walk(filepath.Join(st.Dir, "current"), func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(filepath.Join(st.Dir, "current"), p)
		got[filepath.ToSlash(rel)] = true
		return nil
	})
	for _, want := range []string{"index.html", "app.js"} {
		if !got[want] {
			t.Errorf("falta %s en la release", want)
		}
	}
	for _, bad := range []string{"node_modules/pkg/index.js", ".git/config", ".env", ".hidden.txt", ".prompt2site.json", "big.bin"} {
		if got[bad] {
			t.Errorf("%s no debería estar en la release", bad)
		}
	}
	if len(sum.Excluded) < 4 {
		t.Errorf("Excluded = %v, esperaba al menos node_modules, .git, .env y big.bin", sum.Excluded)
	}
	if len(sum.Warnings) != 1 || sum.Warnings[0] != ".env" {
		t.Errorf("Warnings = %v, esperaba [.env]", sum.Warnings)
	}
	if sum.ReleaseDir != filepath.Join(st.Dir, "current") {
		t.Errorf("ReleaseDir = %s", sum.ReleaseDir)
	}
}

func TestPublishSymlinkSkipped(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "index.html"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secreto.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(src, "link")); err != nil {
		t.Skipf("symlinks no disponibles: %v", err)
	}
	st := newStore(t)
	sum, err := st.Publish(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if sum.Files != 1 {
		t.Fatalf("Files = %d, esperaba 1 (el symlink no se copia)", sum.Files)
	}
}

func TestPublishSecretBlocks(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "index.html"), []byte("clave: sk-abcdefghijklmnopqrstuvwx"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := newStore(t)
	_, err := st.Publish(src, Options{})
	se, ok := err.(*SecretsError)
	if !ok {
		t.Fatalf("err = %v, esperaba SecretsError", err)
	}
	if len(se.Findings) == 0 {
		t.Fatal("sin hallazgos")
	}
	entries, _ := os.ReadDir(st.Dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".staging-") {
			t.Errorf("staging abandonado: %s", e.Name())
		}
	}
	// Con la bandera explícita pasa.
	if _, err := st.Publish(src, Options{AllowSecrets: true}); err != nil {
		t.Fatalf("AllowSecrets: %v", err)
	}
}

func TestPublishPrivateKeyBlocks(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "index.html"), []byte("-----BEGIN PRIVATE KEY-----\nMIIE\n-----END PRIVATE KEY-----"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := newStore(t)
	if _, err := st.Publish(src, Options{}); err == nil {
		t.Fatal("BEGIN PRIVATE KEY debería bloquear")
	} else if _, ok := err.(*SecretsError); !ok {
		t.Fatalf("err = %v, esperaba SecretsError", err)
	}
}

func TestSwapAndRetention(t *testing.T) {
	st := newStore(t)
	for i := 1; i <= 5; i++ {
		src := t.TempDir()
		content := "versión " + string(rune('0'+i))
		if err := os.WriteFile(filepath.Join(src, "index.html"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := st.Publish(src, Options{}); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(filepath.Join(st.Dir, "current", "index.html"))
	if err != nil || string(data) != "versión 5" {
		t.Fatalf("current = %q (err %v), esperaba \"versión 5\"", data, err)
	}
	entries, _ := os.ReadDir(st.Dir)
	archives := 0
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "r-") {
			archives++
		}
	}
	if archives != 3 {
		t.Fatalf("archivos r-* = %d, esperaba 3 (retención)", archives)
	}
}

// TestSwapKeepsServing verifica que actualizar un sitio no corta la versión
// online: el servidor sigue apuntando a "current" y sirve la nueva release
// sin reiniciarse (criterio de aceptación 10).
func TestSwapKeepsServing(t *testing.T) {
	st := newStore(t)
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "index.html"), []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Publish(src, Options{}); err != nil {
		t.Fatal(err)
	}
	srv, err := server.New(server.Options{Root: filepath.Join(st.Dir, "current"), Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		req := httptest.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rr, req)
		if rr.Code != 200 || !strings.Contains(rr.Body.String(), want) {
			t.Fatalf("GET / = %d %q, esperaba %q", rr.Code, rr.Body.String(), want)
		}
	}
	check("v1")
	src2 := t.TempDir()
	if err := os.WriteFile(filepath.Join(src2, "index.html"), []byte("v2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Publish(src2, Options{}); err != nil {
		t.Fatal(err)
	}
	check("v2")
}
