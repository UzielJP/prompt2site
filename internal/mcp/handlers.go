package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"prompt2site/internal/inspect"
	"prompt2site/internal/release"
	"prompt2site/internal/scaffold"
	"prompt2site/internal/server"
	"prompt2site/internal/state"
	"prompt2site/internal/templates"
)

func toolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "inspect_directory",
			Description: "Inspecciona una carpeta y sugiere el template más adecuado para generar un sitio web. Devuelve la lista de archivos detectados, el tipo sugerido y un content.json propuesto.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Ruta absoluta a la carpeta a inspeccionar",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "list_templates",
			Description: "Lista los templates disponibles para generar sitios web, con nombre, descripción y tipo de contenido que esperan.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "scaffold_site",
			Description: "Genera un sitio web completo en <carpeta>/site/ usando un template y los archivos de la carpeta. Opcionalmente recibe un content.json personalizado.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Ruta absoluta a la carpeta con los assets",
					},
					"template": map[string]any{
						"type":        "string",
						"description": "Nombre del template (vacío = auto-detectar)",
					},
					"content": map[string]any{
						"type":        "object",
						"description": "Contenido del content.json (opcional, se genera automáticamente si no se provee)",
					},
					"force": map[string]any{
						"type":        "boolean",
						"description": "Sobrescribir site/ si ya existe",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "publish_site",
			Description: "Publica un sitio web. Sin confirm=true solo muestra el resumen de lo que se va a exponer (modo dry-run). Con confirm=true publica efectivamente.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Ruta absoluta a la carpeta (debe contener site/)",
					},
					"name": map[string]any{
						"type":        "string",
						"description": "Nombre del sitio",
					},
					"mode": map[string]any{
						"type":        "string",
						"enum":        []string{"quick", "named", "ssh"},
						"description": "Modo de túnel (default: quick)",
					},
					"confirm": map[string]any{
						"type":        "boolean",
						"description": "true = publicar de verdad; false = solo mostrar resumen",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "site_status",
			Description: "Devuelve el estado de todos los sitios publicados: URL, modo, salud, última recuperación.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "stop_site",
			Description: "Detiene y despublica un sitio.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "Nombre del sitio a detener",
					},
					"all": map[string]any{
						"type":        "boolean",
						"description": "Detener todos los sitios",
					},
				},
			},
		},
	}
}

type inspectDirArgs struct {
	Path string `json:"path"`
}

type scaffoldSiteArgs struct {
	Path     string          `json:"path"`
	Template string          `json:"template,omitempty"`
	Content  json.RawMessage `json:"content,omitempty"`
	Force    bool            `json:"force,omitempty"`
}

// PublishSiteParams representa los argumentos de la tool publish_site.
type PublishSiteParams struct {
	Path    string `json:"path"`
	Name    string `json:"name,omitempty"`
	Mode    string `json:"mode,omitempty"`
	Confirm bool   `json:"confirm,omitempty"`
}

// StopSiteParams representa los argumentos de la tool stop_site.
type StopSiteParams struct {
	Name string `json:"name,omitempty"`
	All  bool   `json:"all,omitempty"`
}

func (s *Server) callTool(_ context.Context, params CallToolParams) (*CallToolResult, *RPCError) {
	switch params.Name {
	case "inspect_directory":
		var args inspectDirArgs
		if err := parseArgs(params.Arguments, &args); err != nil || args.Path == "" {
			return nil, &RPCError{Code: ErrCodeInvalidParams, Message: "inspect_directory requiere el parámetro 'path'"}
		}
		res, err := inspect.Inspect(args.Path)
		if err != nil {
			return toolErrorResult(err), nil
		}
		return toolJSONResult(res), nil

	case "list_templates":
		list, err := templates.List()
		if err != nil {
			return toolErrorResult(err), nil
		}
		return toolJSONResult(list), nil

	case "scaffold_site":
		var args scaffoldSiteArgs
		if err := parseArgs(params.Arguments, &args); err != nil || args.Path == "" {
			return nil, &RPCError{Code: ErrCodeInvalidParams, Message: "scaffold_site requiere el parámetro 'path'"}
		}
		contentPath := ""
		if len(bytes.TrimSpace(args.Content)) > 0 && string(bytes.TrimSpace(args.Content)) != "null" {
			tmp, err := os.CreateTemp("", "prompt2site-mcp-content-*.json")
			if err != nil {
				return toolErrorResult(err), nil
			}
			contentPath = tmp.Name()
			defer os.Remove(contentPath)
			if _, err := tmp.Write(args.Content); err != nil {
				tmp.Close()
				return toolErrorResult(err), nil
			}
			tmp.Close()
		}
		res, err := scaffold.Run(scaffold.Options{
			SourceDir:   args.Path,
			Template:    args.Template,
			ContentJSON: contentPath,
			Force:       args.Force,
		})
		if err != nil {
			return toolErrorResult(err), nil
		}
		return toolJSONResult(res), nil

	case "publish_site":
		var args PublishSiteParams
		if err := parseArgs(params.Arguments, &args); err != nil || args.Path == "" {
			return nil, &RPCError{Code: ErrCodeInvalidParams, Message: "publish_site requiere el parámetro 'path'"}
		}
		if args.Mode == "" {
			args.Mode = "quick"
		}
		switch args.Mode {
		case "quick", "named", "ssh":
		default:
			return toolErrorResult(fmt.Errorf("modo inválido %q (use quick, named o ssh)", args.Mode)), nil
		}
		out, err := s.handlePublishSite(args)
		if err != nil {
			return toolErrorResult(err), nil
		}
		return toolJSONResult(out), nil

	case "site_status":
		out, err := s.handleSiteStatus()
		if err != nil {
			return toolErrorResult(err), nil
		}
		return toolJSONResult(out), nil

	case "stop_site":
		var args StopSiteParams
		if err := parseArgs(params.Arguments, &args); err != nil || (!args.All && args.Name == "") {
			return nil, &RPCError{Code: ErrCodeInvalidParams, Message: "stop_site requiere 'name' o 'all: true'"}
		}
		out, err := s.handleStopSite(args)
		if err != nil {
			return toolErrorResult(err), nil
		}
		return toolJSONResult(out), nil

	default:
		return nil, &RPCError{
			Code:    ErrCodeMethodNotFound,
			Message: fmt.Sprintf("tool desconocida: %q", params.Name),
		}
	}
}

func (s *Server) handlePublishSite(args PublishSiteParams) (any, error) {
	abs, err := filepath.Abs(args.Path)
	if err != nil {
		return nil, err
	}
	siteDir := filepath.Join(abs, "site")
	if fi, err := os.Stat(siteDir); err != nil || !fi.IsDir() {
		if _, scErr := scaffold.Run(scaffold.Options{SourceDir: abs}); scErr != nil {
			return nil, fmt.Errorf("no existe %s y falló el scaffold automático (%w)", siteDir, scErr)
		}
	}
	cfgPath := filepath.Join(siteDir, ".prompt2site.json")
	if _, err := os.Stat(cfgPath); err == nil {
		if _, err := server.LoadSiteConfig(cfgPath); err != nil {
			return nil, err
		}
	}

	name := args.Name
	if name == "" {
		name = sanitizeSiteName(filepath.Base(abs))
	}
	releasesDir, err := state.ReleasesDir(name)
	if err != nil {
		return nil, err
	}
	if err := state.Ensure(filepath.Dir(releasesDir)); err != nil {
		return nil, err
	}

	sum, err := (&release.Store{Dir: releasesDir}).Publish(siteDir, release.Options{})
	if err != nil {
		return nil, err
	}

	// Sin confirm=true: devolvemos únicamente el resumen sin exponer a internet.
	if !args.Confirm {
		return map[string]any{
			"requiresConfirmation": true,
			"published":            false,
			"site":                 sum.Site,
			"folder":               sum.Folder,
			"files":                sum.Files,
			"bytes":                sum.Bytes,
			"excluded":             sum.Excluded,
			"warnings":             sum.Warnings,
			"mode":                 args.Mode,
			"message":              "Previsualización lista. Mostrá este resumen al usuario y pedí confirmación explícita antes de volver a llamar con confirm=true.",
		}, nil
	}

	if s.PublishFunc != nil {
		return s.PublishFunc(args)
	}

	req := map[string]any{
		"name":    name,
		"folder":  abs,
		"siteDir": siteDir,
		"mode":    args.Mode,
		"modes":   defaultFallbackModes(args.Mode),
	}
	var resp struct {
		Site     string `json:"site"`
		Mode     string `json:"mode"`
		LocalURL string `json:"localUrl"`
	}
	if err := callDaemonAPI(http.MethodPost, "/publish", req, &resp); err != nil {
		return nil, err
	}

	publicURL := waitDaemonPublicURL(name)
	return map[string]any{
		"published": true,
		"site":      resp.Site,
		"mode":      resp.Mode,
		"localUrl":  resp.LocalURL,
		"publicUrl": publicURL,
	}, nil
}

func (s *Server) handleSiteStatus() (any, error) {
	if s.StatusFunc != nil {
		return s.StatusFunc()
	}
	var st map[string]any
	if err := callDaemonAPI(http.MethodGet, "/status", nil, &st); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *Server) handleStopSite(args StopSiteParams) (any, error) {
	if s.StopFunc != nil {
		return s.StopFunc(args)
	}
	var resp map[string]any
	req := map[string]any{
		"name": args.Name,
		"all":  args.All,
	}
	if err := callDaemonAPI(http.MethodPost, "/stop", req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func callDaemonAPI(method, path string, reqBody, respBody any) error {
	dir, err := state.Dir()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(dir, "daemon.json"))
	if err != nil {
		return fmt.Errorf("el demonio de prompt2site no está activo (%w)", err)
	}
	var info struct {
		Port  int    `json:"port"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return err
	}

	var body io.Reader
	if reqBody != nil {
		raw, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d%s", info.Port, path)
	hr, err := http.NewRequest(method, url, body)
	if err != nil {
		return err
	}
	hr.Header.Set("X-Prompt2site-Token", info.Token)
	if reqBody != nil {
		hr.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(hr)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	respData, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("demonio HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(respData)))
	}
	if respBody != nil && len(respData) > 0 {
		return json.Unmarshal(respData, respBody)
	}
	return nil
}

func waitDaemonPublicURL(name string) string {
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		var st struct {
			Sites []struct {
				Name      string `json:"name"`
				PublicURL string `json:"publicUrl"`
			} `json:"sites"`
		}
		if err := callDaemonAPI(http.MethodGet, "/status", nil, &st); err == nil {
			for _, s := range st.Sites {
				if s.Name == name && s.PublicURL != "" {
					return s.PublicURL
				}
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return ""
}

func defaultFallbackModes(mode string) []string {
	switch mode {
	case "named":
		return []string{"named", "ssh"}
	case "ssh":
		return []string{"ssh"}
	default:
		return []string{"quick", "ssh"}
	}
}

func sanitizeSiteName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "sitio"
	}
	return out
}

func parseArgs(raw json.RawMessage, dst any) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	return json.Unmarshal(raw, dst)
}

func toolJSONResult(v any) *CallToolResult {
	data, _ := json.MarshalIndent(v, "", "  ")
	return &CallToolResult{
		Content: []ToolContent{
			{
				Type: "text",
				Text: string(data),
			},
		},
	}
}

func toolErrorResult(err error) *CallToolResult {
	return &CallToolResult{
		IsError: true,
		Content: []ToolContent{
			{
				Type: "text",
				Text: err.Error(),
			},
		},
	}
}
