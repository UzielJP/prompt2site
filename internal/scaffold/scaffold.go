package scaffold

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"prompt2site/internal/inspect"
	"prompt2site/internal/templates"
)

// Options configura la generación de site/.
type Options struct {
	SourceDir   string // carpeta del usuario con assets
	Template    string // nombre del template (vacío = auto-detectar)
	ContentJSON string // path a content.json ya existente (vacío = generar)
	OutputDir   string // default: <SourceDir>/site
	Force       bool   // sobrescribir site/ existente
}

// Result describe el sitio generado por scaffold.Run.
type Result struct {
	Template    string   `json:"template"`
	OutputDir   string   `json:"outputDir"`
	Files       int      `json:"files"`
	Bytes       int64    `json:"bytes"`
	ContentPath string   `json:"contentPath"` // ruta al content.json generado
	ConfigPath  string   `json:"configPath"`  // ruta al .prompt2site.json generado
	Warnings    []string `json:"warnings,omitempty"`
}

// Run genera el directorio site/ listo para publicar a partir de opts.
func Run(opts Options) (*Result, error) {
	if opts.SourceDir == "" {
		return nil, fmt.Errorf("scaffold: SourceDir es obligatorio")
	}
	absSource, err := filepath.Abs(opts.SourceDir)
	if err != nil {
		return nil, fmt.Errorf("scaffold: %w", err)
	}

	inspectRes, err := inspect.Inspect(absSource)
	if err != nil {
		return nil, fmt.Errorf("scaffold: %w", err)
	}

	tmplName := strings.TrimSpace(opts.Template)
	if tmplName == "" {
		tmplName = inspectRes.SuggestedTemplate
	}

	meta, err := templates.Get(tmplName)
	if err != nil {
		return nil, fmt.Errorf("scaffold: %w", err)
	}
	tmplFS, err := templates.Files(tmplName)
	if err != nil {
		return nil, fmt.Errorf("scaffold: %w", err)
	}

	var warnings []string
	warnings = append(warnings, inspectRes.Warnings...)
	if w := checkTemplateMismatchWarning(tmplName, inspectRes.Items); w != "" {
		warnings = append(warnings, w)
	}

	outDir := opts.OutputDir
	if outDir == "" {
		outDir = filepath.Join(absSource, "site")
	} else {
		outDir, err = filepath.Abs(outDir)
		if err != nil {
			return nil, fmt.Errorf("scaffold: %w", err)
		}
	}

	if _, err := os.Stat(outDir); err == nil {
		if !opts.Force {
			return nil, fmt.Errorf("scaffold: site/ ya existe (%s), usá --force para sobrescribir", outDir)
		}
		if err := os.RemoveAll(outDir); err != nil {
			return nil, fmt.Errorf("scaffold: no se pudo limpiar %s: %w", outDir, err)
		}
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("scaffold: %w", err)
	}

	res := &Result{
		Template:  tmplName,
		OutputDir: outDir,
		Warnings:  warnings,
	}

	// 5. Copiar archivos del template (index.html, style.css, app.js y _shared/) a OutputDir.
	entries, err := fs.ReadDir(tmplFS, ".")
	if err != nil {
		return nil, fmt.Errorf("scaffold: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || e.Name() == "template.json" {
			continue
		}
		data, err := fs.ReadFile(tmplFS, e.Name())
		if err != nil {
			return nil, fmt.Errorf("scaffold: leyendo %s: %w", e.Name(), err)
		}
		dst := filepath.Join(outDir, e.Name())
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return nil, fmt.Errorf("scaffold: escribiendo %s: %w", dst, err)
		}
		res.Files++
		res.Bytes += int64(len(data))
	}

	// 6. Copiar assets del usuario a subcarpetas dentro de OutputDir (games/ o assets/).
	assetSubdir := "assets"
	if tmplName == "wasm-games" {
		assetSubdir = "games"
	}
	for _, it := range inspectRes.Items {
		srcFile := filepath.Join(absSource, filepath.FromSlash(it.RelPath))
		dstFile := filepath.Join(outDir, assetSubdir, filepath.FromSlash(it.RelPath))
		if err := os.MkdirAll(filepath.Dir(dstFile), 0o755); err != nil {
			return nil, fmt.Errorf("scaffold: %w", err)
		}
		n, err := copyFile(srcFile, dstFile)
		if err != nil {
			return nil, fmt.Errorf("scaffold: copiando %s: %w", it.RelPath, err)
		}
		res.Files++
		res.Bytes += n
	}

	// 7. Generar o cargar content.json y escribirlo en OutputDir/content.json.
	var content inspect.Content
	if opts.ContentJSON != "" {
		loaded, err := inspect.LoadContent(opts.ContentJSON)
		if err != nil {
			return nil, fmt.Errorf("scaffold: %w", err)
		}
		content = *loaded
	} else {
		title := inspectRes.Content.Title
		content = inspect.BuildContent(title, inspectRes.Items, tmplName)
	}

	contentBytes, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("scaffold: serializando content.json: %w", err)
	}
	contentBytes = append(contentBytes, '\n')
	contentPath := filepath.Join(outDir, "content.json")
	if err := os.WriteFile(contentPath, contentBytes, 0o644); err != nil {
		return nil, fmt.Errorf("scaffold: escribiendo content.json: %w", err)
	}
	res.ContentPath = contentPath
	res.Files++
	res.Bytes += int64(len(contentBytes))

	// 8. Generar .prompt2site.json desde template.json.prompt2siteConfig.
	cfg := meta.Prompt2siteConfig
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	cfgBytes, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("scaffold: serializando .prompt2site.json: %w", err)
	}
	cfgBytes = append(cfgBytes, '\n')
	configPath := filepath.Join(outDir, ".prompt2site.json")
	if err := os.WriteFile(configPath, cfgBytes, 0o644); err != nil {
		return nil, fmt.Errorf("scaffold: escribiendo .prompt2site.json: %w", err)
	}
	res.ConfigPath = configPath
	res.Files++
	res.Bytes += int64(len(cfgBytes))

	// 9. Validar el resultado post-scaffold.
	valErrs, err := Validate(outDir)
	if err != nil {
		return nil, fmt.Errorf("scaffold: %w", err)
	}
	if len(valErrs) > 0 {
		var msgs []string
		for _, ve := range valErrs {
			msgs = append(msgs, ve.Error())
		}
		return res, fmt.Errorf("scaffold: validación post-scaffold falló:\n  - %s", strings.Join(msgs, "\n  - "))
	}

	return res, nil
}

func checkTemplateMismatchWarning(tmplName string, items []inspect.Item) string {
	switch tmplName {
	case "wasm-games":
		for _, it := range items {
			if it.Type == "wasm" {
				return ""
			}
		}
		return "el template 'wasm-games' fue seleccionado pero no se detectaron archivos .wasm en la carpeta"
	case "photo-wall":
		for _, it := range items {
			if it.Type == "image" {
				return ""
			}
		}
		return "el template 'photo-wall' fue seleccionado pero no se detectaron imágenes en la carpeta"
	case "docs":
		for _, it := range items {
			if it.Type == "markdown" || it.Type == "doc" || it.Type == "pdf" {
				return ""
			}
		}
		return "el template 'docs' fue seleccionado pero no se detectaron documentos (.md, .txt, .pdf) en la carpeta"
	}
	return ""
}

func copyFile(src, dst string) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer out.Close()
	return io.Copy(out, in)
}
