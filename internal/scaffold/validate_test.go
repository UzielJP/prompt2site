package scaffold

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateValidSite(t *testing.T) {
	dir := t.TempDir()
	createAssets(t, dir, map[string]string{
		"a.jpg": "JPG",
		"b.jpg": "JPG",
	})

	res, err := Run(Options{SourceDir: dir})
	if err != nil {
		t.Fatalf("Run() falló: %v", err)
	}

	errs, err := Validate(res.OutputDir)
	if err != nil {
		t.Fatalf("Validate() devolvió error de ejecución: %v", err)
	}
	if len(errs) != 0 {
		t.Errorf("len(errs) = %d, esperaba 0: %v", len(errs), errs)
	}
}

func TestValidateMissingEntryFile(t *testing.T) {
	dir := t.TempDir()
	createAssets(t, dir, map[string]string{
		"foto.jpg": "JPG",
	})

	res, err := Run(Options{SourceDir: dir})
	if err != nil {
		t.Fatalf("Run() falló: %v", err)
	}

	// Eliminar el asset copiado para provocar que item.entry apunte a un archivo inexistente (sin thumb).
	brokenContent := `{
  "version": 1,
  "template": "file-gallery",
  "title": "Test",
  "items": [
    {
      "id": "foto",
      "name": "Foto",
      "entry": "assets/inexistente.pdf",
      "type": "pdf"
    }
  ]
}`
	if err := os.WriteFile(res.ContentPath, []byte(brokenContent), 0o644); err != nil {
		t.Fatal(err)
	}

	errs, err := Validate(res.OutputDir)
	if err != nil {
		t.Fatalf("Validate() falló: %v", err)
	}
	if len(errs) != 1 {
		t.Fatalf("len(errs) = %d, esperaba 1: %v", len(errs), errs)
	}
}

func TestValidateMissingIndexHTML(t *testing.T) {
	dir := t.TempDir()
	createAssets(t, dir, map[string]string{
		"doc.md": "# Hola",
	})

	res, err := Run(Options{SourceDir: dir})
	if err != nil {
		t.Fatalf("Run() falló: %v", err)
	}

	if err := os.Remove(filepath.Join(res.OutputDir, "index.html")); err != nil {
		t.Fatal(err)
	}

	errs, err := Validate(res.OutputDir)
	if err != nil {
		t.Fatalf("Validate() falló: %v", err)
	}
	if len(errs) != 1 {
		t.Fatalf("len(errs) = %d, esperaba 1: %v", len(errs), errs)
	}
	if errs[0].Path != "index.html" {
		t.Errorf("Path = %q, esperaba index.html", errs[0].Path)
	}
}
