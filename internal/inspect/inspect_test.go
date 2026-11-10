package inspect

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInspectWasmGames(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"index.html": "<html></html>",
	}
	for i := 1; i <= 5; i++ {
		files[fmt.Sprintf("game%d.wasm", i)] = "\x00asm\x01\x00\x00\x00"
	}
	writeFiles(t, dir, files)

	res, err := Inspect(dir)
	if err != nil {
		t.Fatalf("Inspect falló: %v", err)
	}
	if res.SuggestedTemplate != "wasm-games" {
		t.Errorf("SuggestedTemplate = %q, esperaba wasm-games", res.SuggestedTemplate)
	}
	if res.Confidence != "high" {
		t.Errorf("Confidence = %q, esperaba high", res.Confidence)
	}
	if res.FileCount != 6 {
		t.Errorf("FileCount = %d, esperaba 6", res.FileCount)
	}
	if len(res.Content.Items) != 5 {
		t.Errorf("Content.Items = %d, esperaba 5 juegos WASM", len(res.Content.Items))
	}
	if err := ValidateContent(&res.Content); err != nil {
		t.Errorf("Content inválido: %v", err)
	}
}

func TestInspectPhotoWall(t *testing.T) {
	dir := t.TempDir()
	files := make(map[string]string)
	for i := 1; i <= 10; i++ {
		files[fmt.Sprintf("photo-%02d.jpg", i)] = "fake-jpeg-data"
	}
	writeFiles(t, dir, files)

	res, err := Inspect(dir)
	if err != nil {
		t.Fatalf("Inspect falló: %v", err)
	}
	if res.SuggestedTemplate != "photo-wall" {
		t.Errorf("SuggestedTemplate = %q, esperaba photo-wall", res.SuggestedTemplate)
	}
	if res.Confidence != "high" {
		t.Errorf("Confidence = %q, esperaba high", res.Confidence)
	}
	if res.FileCount != 10 {
		t.Errorf("FileCount = %d, esperaba 10", res.FileCount)
	}
}

func TestInspectDocs(t *testing.T) {
	dir := t.TempDir()
	files := make(map[string]string)
	for i := 1; i <= 8; i++ {
		files[fmt.Sprintf("apunte-%d.md", i)] = "# Apunte\nContenido"
	}
	writeFiles(t, dir, files)

	res, err := Inspect(dir)
	if err != nil {
		t.Fatalf("Inspect falló: %v", err)
	}
	if res.SuggestedTemplate != "docs" {
		t.Errorf("SuggestedTemplate = %q, esperaba docs", res.SuggestedTemplate)
	}
	if res.Confidence != "high" {
		t.Errorf("Confidence = %q, esperaba high", res.Confidence)
	}
	if res.FileCount != 8 {
		t.Errorf("FileCount = %d, esperaba 8", res.FileCount)
	}
}

func TestInspectFileGalleryMixed(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"informe.pdf":  "%PDF-1.4",
		"manual.pdf":   "%PDF-1.4",
		"backup.zip":   "PK\x03\x04",
		"diagrama.png": "PNG",
	})

	res, err := Inspect(dir)
	if err != nil {
		t.Fatalf("Inspect falló: %v", err)
	}
	if res.SuggestedTemplate != "file-gallery" {
		t.Errorf("SuggestedTemplate = %q, esperaba file-gallery", res.SuggestedTemplate)
	}
	if res.Confidence != "high" {
		t.Errorf("Confidence = %q, esperaba high", res.Confidence)
	}
}

func TestInspectLanding(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"hero.png":  "PNG",
		"README.md": "# Bienvenido",
	})

	res, err := Inspect(dir)
	if err != nil {
		t.Fatalf("Inspect falló: %v", err)
	}
	if res.SuggestedTemplate != "landing" {
		t.Errorf("SuggestedTemplate = %q, esperaba landing", res.SuggestedTemplate)
	}
	if res.Confidence != "medium" {
		t.Errorf("Confidence = %q, esperaba medium", res.Confidence)
	}
}

func TestInspectEmptyDir(t *testing.T) {
	dir := t.TempDir()
	_, err := Inspect(dir)
	if err == nil {
		t.Fatal("esperaba error en carpeta vacía, obtuvo nil")
	}
}

func TestInspectIgnoresGitNodeModulesAndDotfiles(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		".git/config":               "git config",
		"node_modules/pkg/index.js": "module.exports = {}",
		".env":                      "SECRET=123",
		".DS_Store":                 "junk",
		"docs/guia-1.md":            "# Guía 1",
		"docs/guia-2.md":            "# Guía 2",
	})

	res, err := Inspect(dir)
	if err != nil {
		t.Fatalf("Inspect falló: %v", err)
	}
	if res.FileCount != 2 {
		t.Fatalf("FileCount = %d, esperaba 2 (items: %+v)", res.FileCount, res.Items)
	}
	for _, it := range res.Items {
		if strings.Contains(it.RelPath, ".git") || strings.Contains(it.RelPath, "node_modules") {
			t.Errorf("archivo excluido apareció en items: %s", it.RelPath)
		}
		if strings.Contains(it.RelPath, "\\") {
			t.Errorf("RelPath contiene backslash en lugar de slash: %s", it.RelPath)
		}
	}
	if len(res.Warnings) == 0 {
		t.Errorf("esperaba warning por .env presente")
	}
}

func TestParseContentDisallowUnknownFields(t *testing.T) {
	validJSON := []byte(`{
		"version": 1,
		"template": "wasm-games",
		"title": "Mis juegos",
		"theme": "dark",
		"items": [
			{
				"id": "doom",
				"name": "Doom",
				"entry": "games/doom.wasm",
				"type": "wasm",
				"extra": {"fps": 60}
			}
		]
	}`)
	c, err := ParseContent(validJSON)
	if err != nil {
		t.Fatalf("ParseContent falló en JSON válido: %v", err)
	}
	if c.Template != "wasm-games" || len(c.Items) != 1 {
		t.Errorf("contenido inesperado: %+v", c)
	}

	unknownFieldJSON := []byte(`{
		"version": 1,
		"template": "wasm-games",
		"title": "Mis juegos",
		"unknownKey": true,
		"items": []
	}`)
	if _, err := ParseContent(unknownFieldJSON); err == nil {
		t.Error("esperaba error por clave desconocida en content.json")
	}

	// Verificar round-trip del Content generado por Inspect.
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"demo.wasm": "\x00asm"})
	res, err := Inspect(dir)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(res.Content)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseContent(raw); err != nil {
		t.Errorf("el Content generado por Inspect no pasa ParseContent: %v", err)
	}
}
