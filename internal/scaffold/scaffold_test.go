package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"prompt2site/internal/inspect"
	"prompt2site/internal/server"
)

func createAssets(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, data := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestScaffoldWasmGames(t *testing.T) {
	dir := t.TempDir()
	createAssets(t, dir, map[string]string{
		"doom.wasm":        "\x00asm\x01\x00\x00\x00",
		"doom.js":          "console.log('doom');",
		"snake/index.html": "<html><body>Snake</body></html>",
		"snake/snake.wasm": "\x00asm\x01\x00\x00\x00",
	})

	res, err := Run(Options{SourceDir: dir})
	if err != nil {
		t.Fatalf("Run() falló: %v", err)
	}
	if res.Template != "wasm-games" {
		t.Errorf("Template = %q, esperaba wasm-games", res.Template)
	}

	c, err := inspect.LoadContent(res.ContentPath)
	if err != nil {
		t.Fatalf("LoadContent falló: %v", err)
	}
	if len(c.Items) != 2 {
		t.Errorf("Items = %d, esperaba 2", len(c.Items))
	}

	cfg, err := server.LoadSiteConfig(res.ConfigPath)
	if err != nil {
		t.Fatalf("LoadSiteConfig falló: %v", err)
	}
	if cfg.Headers["Cross-Origin-Opener-Policy"] != "same-origin" {
		t.Errorf("COOP header faltante: %+v", cfg.Headers)
	}
	if cfg.Headers["Cross-Origin-Embedder-Policy"] != "require-corp" {
		t.Errorf("COEP header faltante: %+v", cfg.Headers)
	}
}

func TestScaffoldPhotoWallExplicit(t *testing.T) {
	dir := t.TempDir()
	createAssets(t, dir, map[string]string{
		"foto1.jpg": "JPG1",
		"foto2.png": "PNG2",
	})

	res, err := Run(Options{
		SourceDir: dir,
		Template:  "photo-wall",
	})
	if err != nil {
		t.Fatalf("Run() falló: %v", err)
	}
	if res.Template != "photo-wall" {
		t.Errorf("Template = %q, esperaba photo-wall", res.Template)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("Warnings inesperados: %v", res.Warnings)
	}
}

func TestScaffoldWasmOnNonWasmProducesWarning(t *testing.T) {
	dir := t.TempDir()
	createAssets(t, dir, map[string]string{
		"nota.md": "# Hola",
	})

	res, err := Run(Options{
		SourceDir: dir,
		Template:  "wasm-games",
	})
	if err != nil {
		t.Fatalf("Run() no debía fallar con template forzado: %v", err)
	}
	if len(res.Warnings) == 0 {
		t.Error("esperaba warning al forzar wasm-games sobre carpeta sin .wasm")
	}
}

func TestScaffoldExistingSiteAndForce(t *testing.T) {
	dir := t.TempDir()
	createAssets(t, dir, map[string]string{
		"doc.md": "# Doc",
	})

	if _, err := Run(Options{SourceDir: dir}); err != nil {
		t.Fatalf("primer Run() falló: %v", err)
	}

	// Segundo Run sin Force -> debe dar error.
	_, err := Run(Options{SourceDir: dir, Force: false})
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("esperaba error mencionando --force, obtuvo: %v", err)
	}

	// Con Force: true -> debe sobrescribir sin error.
	if _, err := Run(Options{SourceDir: dir, Force: true}); err != nil {
		t.Fatalf("Run(Force: true) falló: %v", err)
	}
}

func TestScaffoldCustomContentBrokenPath(t *testing.T) {
	dir := t.TempDir()
	createAssets(t, dir, map[string]string{
		"foto.jpg": "JPG",
	})

	customContentPath := filepath.Join(t.TempDir(), "custom-content.json")
	brokenJSON := `{
		"version": 1,
		"template": "photo-wall",
		"title": "Test",
		"items": [
			{
				"id": "rota",
				"name": "Ruta Rota",
				"entry": "assets/no-existe.jpg",
				"type": "image"
			}
		]
	}`
	if err := os.WriteFile(customContentPath, []byte(brokenJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Run(Options{
		SourceDir:   dir,
		Template:    "photo-wall",
		ContentJSON: customContentPath,
	})
	if err == nil || !strings.Contains(err.Error(), "no-existe.jpg") {
		t.Fatalf("esperaba error de validación por ruta rota en content.json, obtuvo: %v", err)
	}
}
