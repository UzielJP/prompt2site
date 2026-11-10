package state

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadSaveRoundtrip(t *testing.T) {
	t.Setenv("PROMPT2SITE_DIR", t.TempDir())
	f, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Sites) != 0 {
		t.Fatalf("sitios = %d", len(f.Sites))
	}
	f.Upsert(Site{Name: "demo", Mode: "quick", Port: 8080, Status: "running", TunnelToken: "secreto"})
	if err := f.Save(); err != nil {
		t.Fatal(err)
	}

	g, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	s, ok := g.Get("demo")
	if !ok || s.Port != 8080 || s.TunnelToken != "secreto" {
		t.Fatalf("sitio = %+v ok=%v", s, ok)
	}
	g.Remove("demo")
	if _, ok := g.Get("demo"); ok {
		t.Fatal("Remove no eliminó el sitio")
	}
}

func TestSavePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("0600 se verifica solo en Unix")
	}
	t.Setenv("PROMPT2SITE_DIR", t.TempDir())
	f, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	f.Upsert(Site{Name: "demo"})
	if err := f.Save(); err != nil {
		t.Fatal(err)
	}
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos = %o, esperaba 600", fi.Mode().Perm())
	}
}

func TestReleasesDirUsesBase(t *testing.T) {
	t.Setenv("PROMPT2SITE_DIR", t.TempDir())
	got, err := ReleasesDir("../subir")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "subir" {
		t.Fatalf("base = %s", filepath.Base(got))
	}
}
