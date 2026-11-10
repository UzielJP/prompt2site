package cli

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"prompt2site/internal/autostart"
	"prompt2site/internal/release"
	"prompt2site/internal/scaffold"
	"prompt2site/internal/server"
	"prompt2site/internal/state"
)

type publishOpts struct {
	name         string
	mode         string
	port         int
	yes          bool
	allowSecrets bool
	maxFileSize  int64
	publicURL    string
	tunnelToken  string
	fallback     string
}

// cmdPublish implementa `prompt2site publish`.
func (c *ctx) cmdPublish(args []string) int {
	opts := publishOpts{mode: "quick"}
	fs := c.newFlagSet("publish")
	fs.StringVar(&opts.name, "name", "", "nombre del sitio (por defecto, el de la carpeta)")
	fs.StringVar(&opts.mode, "mode", "quick", "modo de túnel: quick, named o ssh")
	fs.IntVar(&opts.port, "port", 0, "puerto local (0 = automático)")
	fs.BoolVar(&opts.yes, "yes", false, "publicar sin pedir confirmación")
	fs.BoolVar(&opts.allowSecrets, "allow-secrets", false, "publicar aunque el escáner encuentre secretos")
	fs.Int64Var(&opts.maxFileSize, "max-file-size", 0, "tamaño máximo de archivo en bytes (0 = 64 MiB)")
	fs.StringVar(&opts.publicURL, "public-url", "", "URL pública para el modo named (https://...)")
	fs.StringVar(&opts.tunnelToken, "tunnel-token", "", "token del túnel named (nunca se loguea)")
	fs.StringVar(&opts.fallback, "fallback", "", "orden de respaldo de modos separado por comas (p. ej. quick,ssh)")
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(c.errOut, "prompt2site publish: se espera exactamente una carpeta")
		return ExitError
	}
	switch opts.mode {
	case "quick", "named", "ssh":
	default:
		fmt.Fprintf(c.errOut, "prompt2site publish: modo inválido %q (quick, named o ssh)\n", opts.mode)
		return ExitError
	}
	if opts.mode == "named" {
		// El mapeo hostname -> servicio se configura en el panel con un
		// puerto fijo (PLAN.md, sección 3).
		if opts.port == 0 {
			fmt.Fprintln(c.errOut, "prompt2site publish: el modo named requiere un puerto fijo (--port)")
			return ExitError
		}
		if opts.publicURL == "" {
			fmt.Fprintln(c.errOut, "prompt2site publish: el modo named requiere --public-url (ver docs/NAMED-TUNNEL.md)")
			return ExitError
		}
		if opts.tunnelToken == "" {
			fmt.Fprintln(c.errOut, "prompt2site publish: el modo named requiere --tunnel-token (ver docs/NAMED-TUNNEL.md)")
			return ExitError
		}
	}
	modes := opts.fallbackModes()
	for _, m := range modes {
		switch m {
		case "quick", "named", "ssh":
		default:
			fmt.Fprintf(c.errOut, "prompt2site publish: modo de respaldo inválido %q\n", m)
			return ExitError
		}
	}

	folder := fs.Arg(0)
	abs, err := filepath.Abs(folder)
	if err != nil {
		fmt.Fprintf(c.errOut, "prompt2site publish: %v\n", err)
		return ExitError
	}
	siteDir := filepath.Join(abs, "site")
	if fi, err := os.Stat(siteDir); err != nil || !fi.IsDir() {
		// Si el usuario o agente olvidó correr `scaffold` antes de `publish`,
		// generamos `site/` automáticamente con el template sugerido.
		if _, scErr := scaffold.Run(scaffold.Options{SourceDir: abs}); scErr != nil {
			fmt.Fprintf(c.errOut, "prompt2site publish: no existe %s y falló el scaffold automático (%v)\n", siteDir, scErr)
			return ExitError
		}
	}
	if _, err := loadSiteConfig(siteDir); err != nil {
		fmt.Fprintf(c.errOut, "prompt2site publish: %v\n", err)
		return ExitError
	}

	name := opts.name
	if name == "" {
		name = sanitizeName(filepath.Base(abs))
	}
	releasesDir, err := state.ReleasesDir(name)
	if err != nil {
		fmt.Fprintf(c.errOut, "prompt2site publish: %v\n", err)
		return ExitError
	}
	if err := state.Ensure(filepath.Dir(releasesDir)); err != nil {
		fmt.Fprintf(c.errOut, "prompt2site publish: %v\n", err)
		return ExitError
	}

	// El resumen se arma localmente (stage + escáner); el demonio repite el
	// proceso al confirmar, así el resumen es fiel a lo que se va a exponer.
	sum, err := (&release.Store{Dir: releasesDir}).Publish(siteDir, release.Options{
		MaxFileSize:  opts.maxFileSize,
		AllowSecrets: opts.allowSecrets,
	})
	if err != nil {
		if se, ok := err.(*release.SecretsError); ok {
			c.printSecrets(se)
			return ExitError
		}
		fmt.Fprintf(c.errOut, "prompt2site publish: %v\n", err)
		return ExitError
	}

	if !opts.yes {
		c.printPublishSummary(sum, opts)
		fmt.Fprintln(c.errOut, "prompt2site publish: sin --yes solo se muestra el resumen (código de salida 2).")
		return ExitNeedConfirm
	}

	client, err := c.ensureDaemon()
	if err != nil {
		fmt.Fprintf(c.errOut, "prompt2site publish: %v\n", err)
		return ExitError
	}
	req := map[string]any{
		"name":         name,
		"folder":       abs,
		"siteDir":      siteDir,
		"mode":         opts.mode,
		"port":         opts.port,
		"allowSecrets": opts.allowSecrets,
		"maxFileSize":  opts.maxFileSize,
		"publicURL":    opts.publicURL,
		"tunnelToken":  opts.tunnelToken,
		"modes":        modes,
	}
	var resp publishResp
	if _, err := client.do(http.MethodPost, "/publish", req, &resp); err != nil {
		fmt.Fprintf(c.errOut, "prompt2site publish: %v\n", err)
		return ExitError
	}

	if os.Getenv("PROMPT2SITE_DIR") == "" {
		if exe, err := resolveDaemonBinary(); err == nil {
			_ = autostart.New().Install(exe)
		}
	}

	publicURL := c.waitPublicURL(client, name)

	if c.json {
		c.outputJSON(map[string]any{
			"site":      resp.Site,
			"mode":      resp.Mode,
			"localUrl":  resp.LocalURL,
			"publicUrl": publicURL,
		})
		return ExitOK
	}
	fmt.Fprintf(c.out, "Sitio %q publicado.\n", resp.Site)
	fmt.Fprintf(c.out, "Local: %s\n", resp.LocalURL)
	if publicURL != "" {
		fmt.Fprintf(c.out, "Público: %s\n", publicURL)
	} else {
		fmt.Fprintln(c.out, "El túnel todavía no tiene URL; mirá `prompt2site status`.")
	}
	if resp.Mode == "quick" {
		fmt.Fprintln(c.errOut, "Aviso: el modo quick usa una URL temporal de Cloudflare, pensada solo para pruebas.")
	}
	return ExitOK
}

// loadSiteConfig lee .prompt2site.json si existe (validación estricta).
func loadSiteConfig(siteDir string) (server.SiteConfig, error) {
	p := filepath.Join(siteDir, ".prompt2site.json")
	if _, err := os.Stat(p); err != nil {
		if os.IsNotExist(err) {
			return server.SiteConfig{}, nil
		}
		return server.SiteConfig{}, err
	}
	return server.LoadSiteConfig(p)
}

// printSecrets muestra los hallazgos del escáner.
func (c *ctx) printSecrets(se *release.SecretsError) {
	if c.json {
		c.outputJSON(map[string]any{"error": "secretos encontrados", "findings": se.Findings})
		return
	}
	fmt.Fprintf(c.errOut, "prompt2site publish: el escáner de secretos bloqueó la publicación (%d hallazgos):\n", len(se.Findings))
	for _, f := range se.Findings {
		fmt.Fprintf(c.errOut, "  - %s:%d (%s): %s\n", f.File, f.Line, f.Pattern, f.Snippet)
	}
	fmt.Fprintln(c.errOut, "Corregí los archivos o usá --allow-secrets solo si estás seguro de lo que exponés.")
}

// printPublishSummary muestra qué se va a exponer.
func (c *ctx) printPublishSummary(sum release.Summary, opts publishOpts) {
	if c.json {
		c.outputJSON(map[string]any{
			"site":     sum.Site,
			"folder":   sum.Folder,
			"files":    sum.Files,
			"bytes":    sum.Bytes,
			"excluded": sum.Excluded,
			"warnings": sum.Warnings,
			"mode":     opts.mode,
			"port":     opts.port,
		})
		return
	}
	fmt.Fprintf(c.out, "Sitio: %s\n", sum.Site)
	fmt.Fprintf(c.out, "Carpeta: %s\n", sum.Folder)
	fmt.Fprintf(c.out, "Archivos: %d (%d bytes)\n", sum.Files, sum.Bytes)
	fmt.Fprintf(c.out, "Modo: %s\n", opts.mode)
	for _, w := range sum.Warnings {
		fmt.Fprintf(c.out, "Aviso: %s quedó excluido (nunca se publica)\n", w)
	}
	for _, e := range sum.Excluded {
		fmt.Fprintf(c.out, "Excluido: %s\n", e)
	}
}

// publishResp es la respuesta de POST /publish.
type publishResp struct {
	Site     string `json:"site"`
	Mode     string `json:"mode"`
	LocalURL string `json:"localUrl"`
}

// statusResp es la respuesta de GET /status.
type statusResp struct {
	Sites []struct {
		Name         string `json:"name"`
		Mode         string `json:"mode"`
		Port         int    `json:"port"`
		LocalURL     string `json:"localUrl"`
		PublicURL    string `json:"publicUrl"`
		Status       string `json:"status"`
		Healthy      bool   `json:"healthy"`
		CreatedAt    string `json:"createdAt"`
		LastRecovery string `json:"lastRecovery"`
	} `json:"sites"`
}

// waitPublicURL espera (hasta 60 s) a que el estado muestre la URL pública.
func (c *ctx) waitPublicURL(client *daemonClient, name string) string {
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		var st statusResp
		if _, err := client.do(http.MethodGet, "/status", nil, &st); err == nil {
			for _, s := range st.Sites {
				if s.Name == name && s.PublicURL != "" {
					return s.PublicURL
				}
			}
		}
		time.Sleep(time.Second)
	}
	return ""
}

func (o *publishOpts) fallbackModes() []string {
	if o.fallback != "" {
		var out []string
		for _, m := range strings.Split(o.fallback, ",") {
			if m = strings.TrimSpace(m); m != "" {
				out = append(out, m)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	switch o.mode {
	case "named":
		return []string{"named", "ssh"}
	case "ssh":
		return []string{"ssh"}
	default:
		return []string{"quick", "ssh"}
	}
}

// sanitizeName normaliza un nombre de sitio: minúsculas, letras, números,
// guiones y guiones bajos.
func sanitizeName(s string) string {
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
