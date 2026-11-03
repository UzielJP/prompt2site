package release

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanPatterns(t *testing.T) {
	cases := []struct {
		content string
		pattern string
	}{
		{"sk-abcdefghijklmnopqrstuvwx", "clave de OpenAI"},
		{"sk-proj-abcdefghijklmnopqrstuvwx", "clave de OpenAI"},
		{"AKIAIOSFODNN7EXAMPLE", "clave de acceso AWS"},
		{"ghp_abcdefghijklmnopqrstuvwxyzABCDEFGHIJK", "token de GitHub"},
		{"github_pat_abcdefghijklmnopqrstuvwxyz123456", "token de GitHub"},
		{"AIzaSyA-1234567890abcdefghijklmnopqrstuv", "clave de API de Google"},
		{"-----BEGIN OPENSSH PRIVATE KEY-----", "clave privada PEM"},
		{"-----BEGIN PGP PRIVATE KEY BLOCK-----", "clave privada PEM"},
		{"xoxb-123456789012-abcdefghijklmnop", "token de Slack"},
		{"sk_live_abcdefghijklmnopqrstuvwxyz", "clave live de Stripe"},
		{`api_key = "abcdefghijkl"`, "asignación de secreto"},
	}
	for _, tc := range cases {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte(tc.content), 0o644); err != nil {
			t.Fatal(err)
		}
		findings, err := ScanDir(dir, 0)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, f := range findings {
			if f.Pattern == tc.pattern {
				found = true
			}
		}
		if !found {
			t.Errorf("contenido %q: no se detectó %q (findings=%v)", tc.content, tc.pattern, findings)
		}
	}
}

func TestScanSkipsBinary(t *testing.T) {
	dir := t.TempDir()
	// "sk-" dentro de un archivo con bytes NUL es binario: se saltea.
	if err := os.WriteFile(filepath.Join(dir, "x.bin"), []byte{0x00, 0x01, 0x02, 0x00, 's', 'k', '-'}, 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := ScanDir(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("binario escaneado: %v", findings)
	}
}

// TestScanEnvFile: ScanDir marca los .env aunque el pipeline de release
// nunca los copie (los excluye la regla de dotfiles antes de escanear).
func TestScanEnvFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("X=1"), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := ScanDir(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) == 0 || findings[0].Pattern != "archivo .env" {
		t.Fatalf("findings = %v", findings)
	}
}

func TestScanCleanFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>hola</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := ScanDir(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("findings = %v", findings)
	}
}
