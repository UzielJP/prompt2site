package cli

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"selfhost/internal/release"
	"selfhost/internal/server"
	"selfhost/internal/state"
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
}

// cmdPublish implementa `selfhost publish`.
func (c *ctx) cmdPublish(args []string) int {
	opts := publishOpts{mode: "quick"}
	fs := c.newFlagSet("publish")
	fs.StringVar(&opts.name, "name", "", "nombre del sitio (por defecto, el de la carpeta)")
	fs.StringVar(&opts.mode, "mode", "quick", "modo de túnel: quick, named o ssh")
	fs.IntVar(&opts.port, "port", 0, "puerto local (0 = automático)")
	fs.BoolVar(&opts.yes, "yes", false, "publicar sin pedir confirmación")
	fs.BoolVar(&opts.allowSecrets, "allow-secrets", false, "publicar aunque el escáner encuentre secretos")
	fs.Int64Var(&opts.maxFileSize, "max-file-size", 0, "tamaño máximo de archivo en bytes (0 = 64 MiB)")
	fs.StringVar(&opts.publicURL, "public-url", "", "URL pública para el modo named")
	fs.StringVar(&opts.tunnelToken, "tunnel-token", "", "token del túnel named (nunca se loguea)")
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(c.errOut, "selfhost publish: se espera exactamente una carpeta")
		return ExitError
	}
	switch opts.mode {
	case "quick", "named", "ssh":
	default:
		fmt.Fprintf(c.errOut, "selfhost publish: modo inválido %q (quick, named o ssh)\n", opts.mode)
		return ExitError
	}

	folder := fs.Arg(0)
	abs, err := filepath.Abs(folder)
	if err != nil {
		fmt.Fprintf(c.errOut, "selfhost publish: %v\n", err)
		return ExitError
	}
	siteDir := filepath.Join(abs, "site")
	if fi, err := os.Stat(siteDir); err != nil || !fi.IsDir() {
		fmt.Fprintf(c.errOut, "selfhost publish: no existe %s (el agente debe generar el sitio en <carpeta>/site/)\n", siteDir)
		return ExitError
	}

	// La configuración se lee del source: la release la excluye (.selfhost.json
	// es dotfile) y el servidor nunca la sirve.
	cfg, err := loadSiteConfig(siteDir)
	if err != nil {
		fmt.Fprintf(c.errOut, "selfhost publish: %v\n", err)
		return ExitError
	}

	name := opts.name
	if name == "" {
		name = sanitizeName(filepath.Base(abs))
	}
	releasesDir, err := state.ReleasesDir(name)
	if err != nil {
		fmt.Fprintf(c.errOut, "selfhost publish: %v\n", err)
		return ExitError
	}
	if err := state.Ensure(filepath.Dir(releasesDir)); err != nil {
		fmt.Fprintf(c.errOut, "selfhost publish: %v\n", err)
		return ExitError
	}

	sum, err := (&release.Store{Dir: releasesDir}).Publish(siteDir, release.Options{
		MaxFileSize:  opts.maxFileSize,
		AllowSecrets: opts.allowSecrets,
	})
	if err != nil {
		if se, ok := err.(*release.SecretsError); ok {
			c.printSecrets(se)
			return ExitError
		}
		fmt.Fprintf(c.errOut, "selfhost publish: %v\n", err)
		return ExitError
	}

	if !opts.yes {
		c.printPublishSummary(sum, opts)
		fmt.Fprintln(c.errOut, "selfhost publish: sin --yes solo se muestra el resumen (código de salida 2).")
		return ExitNeedConfirm
	}

	return c.serveLocal(name, siteDir, sum.ReleaseDir, cfg, opts)
}

// loadSiteConfig lee .selfhost.json si existe (validación estricta).
func loadSiteConfig(siteDir string) (server.SiteConfig, error) {
	p := filepath.Join(siteDir, ".selfhost.json")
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
	fmt.Fprintf(c.errOut, "selfhost publish: el escáner de secretos bloqueó la publicación (%d hallazgos):\n", len(se.Findings))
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

// serveLocal sirve la release en local (H1: sin túnel todavía).
func (c *ctx) serveLocal(name, siteDir, releaseDir string, cfg server.SiteConfig, opts publishOpts) int {
	addr := fmt.Sprintf("127.0.0.1:%d", opts.port)
	if opts.port == 0 {
		p, err := freePort()
		if err != nil {
			fmt.Fprintf(c.errOut, "selfhost publish: %v\n", err)
			return ExitError
		}
		addr = fmt.Sprintf("127.0.0.1:%d", p)
	}
	srv, err := server.New(server.Options{Root: releaseDir, Addr: addr, SiteConfig: cfg})
	if err != nil {
		fmt.Fprintf(c.errOut, "selfhost publish: %v\n", err)
		return ExitError
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve() }()

	localURL := "http://" + srv.Addr()
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := http.Get(localURL + "/")
		if err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			fmt.Fprintf(c.errOut, "selfhost publish: el servidor local no arrancó: %v\n", err)
			return ExitError
		}
		time.Sleep(50 * time.Millisecond)
	}

	if c.json {
		c.outputJSON(map[string]any{"site": name, "mode": opts.mode, "localUrl": localURL, "releaseDir": releaseDir})
	} else {
		fmt.Fprintf(c.out, "Sirviendo %q en %s (local; el túnel llega en los próximos hitos). Ctrl+C para detener.\n", name, localURL)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	select {
	case <-sig:
	case err := <-errCh:
		fmt.Fprintf(c.errOut, "selfhost publish: el servidor terminó: %v\n", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Fprintf(c.errOut, "selfhost publish: shutdown: %v\n", err)
		return ExitError
	}
	return ExitOK
}

func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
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
