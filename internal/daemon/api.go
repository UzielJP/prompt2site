package daemon

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"prompt2site/internal/release"
	"prompt2site/internal/state"
)

// publishRequest es el cuerpo de POST /publish.
type publishRequest struct {
	Name         string   `json:"name"`
	Folder       string   `json:"folder"`
	SiteDir      string   `json:"siteDir"`
	Mode         string   `json:"mode"`
	Port         int      `json:"port"`
	AllowSecrets bool     `json:"allowSecrets"`
	MaxFileSize  int64    `json:"maxFileSize"`
	PublicURL    string   `json:"publicURL,omitempty"`
	TunnelToken  string   `json:"tunnelToken,omitempty"`
	Modes        []string `json:"modes,omitempty"`
}

// siteStatus es lo que devuelve GET /status.
type siteStatus struct {
	Name         string `json:"name"`
	Mode         string `json:"mode"`
	Port         int    `json:"port"`
	LocalURL     string `json:"localUrl"`
	PublicURL    string `json:"publicUrl,omitempty"`
	Status       string `json:"status"`
	Healthy      bool   `json:"healthy"`
	CreatedAt    string `json:"createdAt,omitempty"`
	LastRecovery string `json:"lastRecovery,omitempty"`
}

var siteNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

func (d *Daemon) api() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", d.handleHealth)
	mux.HandleFunc("/publish", d.handlePublish)
	mux.HandleFunc("/status", d.handleStatus)
	mux.HandleFunc("/logs", d.handleLogs)
	mux.HandleFunc("/stop", d.handleStop)
	return d.auth(mux)
}

// auth exige el token (X-Prompt2site-Token o Authorization: Bearer). Nunca se
// loguea el token.
func (d *Daemon) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := r.Header.Get("X-Prompt2site-Token")
		if tok == "" {
			if ah := r.Header.Get("Authorization"); strings.HasPrefix(ah, "Bearer ") {
				tok = strings.TrimPrefix(ah, "Bearer ")
			}
		}
		if tok != d.token {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "no autorizado"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (d *Daemon) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (d *Daemon) handlePublish(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req publishRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "cuerpo inválido"})
		return
	}
	switch req.Mode {
	case "quick", "named", "ssh":
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "modo inválido (quick, named o ssh)"})
		return
	}
	if !siteNameRe.MatchString(req.Name) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "nombre de sitio inválido (letras, números, guiones)"})
		return
	}
	if req.SiteDir == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "siteDir es obligatorio"})
		return
	}

	// Si el sitio ya existe, se detiene (mantiene puerto y releases).
	d.mu.Lock()
	old, exists := d.st.Get(req.Name)
	d.mu.Unlock()
	if exists {
		d.stopRuntime(req.Name)
	}

	releasesDir := filepath.Join(d.stateDir, "releases", req.Name)
	sum, err := (&release.Store{Dir: releasesDir}).Publish(req.SiteDir, release.Options{
		MaxFileSize:  req.MaxFileSize,
		AllowSecrets: req.AllowSecrets,
	})
	if err != nil {
		if se, ok := err.(*release.SecretsError); ok {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "secretos encontrados", "findings": se.Findings})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	port := req.Port
	if port == 0 && exists {
		port = old.Port
	}
	if port == 0 {
		if port, err = freePort(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
	}
	modes := req.Modes
	if len(modes) == 0 {
		modes = defaultModes(req.Mode)
	}
	serverCfg, err := loadSiteConfig(req.SiteDir)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	cfg := state.Site{
		Name:        req.Name,
		Folder:      req.Folder,
		SiteDir:     req.SiteDir,
		Mode:        req.Mode,
		Port:        port,
		PublicURL:   req.PublicURL,
		TunnelToken: req.TunnelToken,
		Status:      "running",
		ReleaseDir:  sum.ReleaseDir,
		CreatedAt:   time.Now().Format(time.RFC3339),
		SPA:         serverCfg.SPA,
		CleanURLs:   serverCfg.CleanURLs,
		Headers:     serverCfg.Headers,
		Modes:       modes,
		FixedURL:    req.Mode == "named" && req.PublicURL != "",
	}
	if exists {
		cfg.CreatedAt = old.CreatedAt
		if old.LastRecovery != "" {
			cfg.LastRecovery = old.LastRecovery
		}
	}
	d.mu.Lock()
	d.st.Upsert(cfg)
	d.st.Save()
	d.mu.Unlock()

	if err := d.startSite(cfg); err != nil {
		d.mu.Lock()
		updated := d.currentSite(req.Name)
		updated.Status = "stopped"
		d.st.Upsert(updated)
		d.st.Save()
		d.mu.Unlock()
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	d.logs.add(req.Name, fmt.Sprintf("publicado (%d archivos, modo %s)", sum.Files, req.Mode))
	writeJSON(w, http.StatusOK, map[string]any{
		"site":     req.Name,
		"mode":     req.Mode,
		"localUrl": fmt.Sprintf("http://127.0.0.1:%d", port),
		"files":    sum.Files,
		"bytes":    sum.Bytes,
	})
}

func (d *Daemon) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	d.mu.Lock()
	snapshot := make([]state.Site, len(d.st.Sites))
	copy(snapshot, d.st.Sites)
	d.mu.Unlock()

	sites := make([]siteStatus, 0, len(snapshot))
	for _, s := range snapshot {
		st := siteStatus{
			Name:         s.Name,
			Mode:         s.Mode,
			Port:         s.Port,
			LocalURL:     fmt.Sprintf("http://127.0.0.1:%d", s.Port),
			PublicURL:    s.PublicURL,
			Status:       s.Status,
			CreatedAt:    s.CreatedAt,
			LastRecovery: s.LastRecovery,
		}
		if s.Status == "running" {
			st.Healthy = probeLocal(s.Port)(r.Context(), s.Port)
			if s.PublicURL != "" {
				st.Healthy = st.Healthy && d.probePublic()(r.Context(), s.PublicURL)
			}
		}
		sites = append(sites, st)
	}
	writeJSON(w, http.StatusOK, map[string]any{"sites": sites})
}

func (d *Daemon) handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Query().Get("name")
	writeJSON(w, http.StatusOK, map[string]any{"events": d.logs.get(name)})
}

func (d *Daemon) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name string `json:"name"`
		All  bool   `json:"all"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "cuerpo inválido"})
		return
	}
	var stopped []string
	if req.All {
		d.mu.Lock()
		names := make([]string, len(d.st.Sites))
		for i, s := range d.st.Sites {
			names[i] = s.Name
		}
		d.mu.Unlock()
		for _, name := range names {
			if err := d.stopSite(name); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			stopped = append(stopped, name)
		}
	} else {
		if req.Name == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "se espera un nombre de sitio"})
			return
		}
		if err := d.stopSite(req.Name); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		stopped = append(stopped, req.Name)
	}
	d.logs.add("", fmt.Sprintf("sitios detenidos: %s", strings.Join(stopped, ", ")))
	writeJSON(w, http.StatusOK, map[string]any{"stopped": stopped})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
