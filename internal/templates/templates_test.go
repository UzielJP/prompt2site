package templates

import (
	"io/fs"
	"testing"
)

func TestListReturnsFiveTemplates(t *testing.T) {
	list, err := List()
	if err != nil {
		t.Fatalf("List() falló: %v", err)
	}
	if len(list) != 5 {
		t.Fatalf("len(List()) = %d, esperaba 5", len(list))
	}
	expected := map[string]bool{
		"docs":         true,
		"file-gallery": true,
		"landing":      true,
		"photo-wall":   true,
		"wasm-games":   true,
	}
	for _, tmpl := range list {
		if !expected[tmpl.Name] {
			t.Errorf("template inesperado %q", tmpl.Name)
		}
		if tmpl.DisplayName == "" || tmpl.Description == "" {
			t.Errorf("template %q tiene metadatos incompletos: %+v", tmpl.Name, tmpl)
		}
	}
}

func TestGetWasmGames(t *testing.T) {
	meta, err := Get("wasm-games")
	if err != nil {
		t.Fatalf("Get(wasm-games) falló: %v", err)
	}
	if meta.Name != "wasm-games" || meta.Version != 1 {
		t.Errorf("meta inesperado: %+v", meta)
	}
	if meta.Prompt2siteConfig.Headers["Cross-Origin-Opener-Policy"] != "same-origin" {
		t.Errorf("falta header COOP en wasm-games: %+v", meta.Prompt2siteConfig.Headers)
	}
	if meta.Prompt2siteConfig.Headers["Cross-Origin-Embedder-Policy"] != "require-corp" {
		t.Errorf("falta header COEP en wasm-games: %+v", meta.Prompt2siteConfig.Headers)
	}
}

func TestGetNonExistent(t *testing.T) {
	if _, err := Get("inexistente"); err == nil {
		t.Fatal("esperaba error para template inexistente")
	}
}

func TestFilesContainsRequiredAssets(t *testing.T) {
	names := []string{"file-gallery", "photo-wall", "landing", "docs", "wasm-games"}
	requiredFiles := []string{"template.json", "index.html", "style.css", "app.js", "reset.css", "utils.js"}

	for _, name := range names {
		tFS, err := Files(name)
		if err != nil {
			t.Fatalf("Files(%q) falló: %v", name, err)
		}
		for _, req := range requiredFiles {
			data, err := fs.ReadFile(tFS, req)
			if err != nil {
				t.Errorf("template %q no contiene %q: %v", name, req, err)
				continue
			}
			if len(data) == 0 {
				t.Errorf("template %q tiene archivo %q vacío", name, req)
			}
		}
	}
}
