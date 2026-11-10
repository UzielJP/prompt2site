package tunnel

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strings"
)

// Named expone el puerto con un túnel nombrado de Cloudflare (URL estable,
// requiere cuenta gratuita y dominio en Cloudflare; ver docs/NAMED-TUNNEL.md).
type Named struct {
	// Binary es la ruta de cloudflared ("" = buscar en PATH/cache).
	Binary string
	// Token del túnel (remotely-managed). Se pasa con --token-file y NUNCA
	// aparece en la línea de comandos ni en los logs.
	Token string
	// PublicURL es el hostname configurado en el panel (https://...).
	PublicURL string
	// PrefixArgs/ExtraArgs para tests.
	PrefixArgs []string
	ExtraArgs  []string
	// Client para la verificación de readiness (tests).
	Client *http.Client
}

// Mode implementa Tunnel.
func (n *Named) Mode() string { return "named" }

// Run implementa Tunnel. Flags verificados con --help del binario real
// cloudflared 2026.10.7 (`--token-file`) y la documentación oficial de
// Cloudflare One (run parameters).
func (n *Named) Run(ctx context.Context, localPort int, events chan<- Event) error {
	bin, err := n.binary()
	if err != nil {
		emit(events, Event{Type: EventExit, Err: err})
		return err
	}
	if n.Token == "" {
		err := errors.New("named: falta el token (usá --tunnel-token)")
		emit(events, Event{Type: EventExit, Err: err})
		return err
	}
	if n.PublicURL == "" {
		err := errors.New("named: falta la URL pública (usá --public-url)")
		emit(events, Event{Type: EventExit, Err: err})
		return err
	}

	tokenFile, err := writeTokenFile(n.Token)
	if err != nil {
		emit(events, Event{Type: EventExit, Err: err})
		return err
	}
	defer os.Remove(tokenFile)

	args := append([]string{}, n.PrefixArgs...)
	args = append(args, "tunnel", "run", "--token-file", tokenFile, "--no-autoupdate")
	args = append(args, n.ExtraArgs...)

	cmd := newTunnelCmd(bin, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("no se pudo lanzar cloudflared: %w", err)
	}
	pid := cmd.Process.Pid

	stopWatch := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			KillTree(cmd.Process)
		case <-stopWatch:
		}
	}()

	// La URL es fija (mapeo hostname -> http://127.0.0.1:PUERTO configurado
	// en el panel): se emite apenas arranca el proceso.
	emit(events, Event{Type: EventURLReady, URL: n.PublicURL, PID: pid})
	if waitURLReady(ctx, n.PublicURL, n.Client) {
		emit(events, Event{Type: EventReady, URL: n.PublicURL, PID: pid})
	}

	// Drenar stdout para que el proceso no se bloquee al llenar el pipe.
	drainDone := make(chan struct{})
	go func() {
		defer close(drainDone)
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
		}
	}()

	waitErr := cmd.Wait()
	close(stopWatch)
	<-drainDone
	emit(events, Event{Type: EventExit, Err: waitErr, PID: pid})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return waitErr
}

func (n *Named) binary() (string, error) {
	if n.Binary != "" {
		return n.Binary, nil
	}
	bin, ok := FindBinary()
	if !ok {
		return "", errors.New("cloudflared no encontrado (ejecutá `prompt2site doctor --fix` para descargarlo)")
	}
	return bin, nil
}

// writeTokenFile escribe el token en un archivo temporal 0600 (el token
// nunca va en argv ni en logs).
func writeTokenFile(token string) (string, error) {
	f, err := os.CreateTemp("", "prompt2site-token-*.txt")
	if err != nil {
		return "", fmt.Errorf("no se pudo crear el archivo de token: %w", err)
	}
	name := f.Name()
	if err := f.Chmod(0o600); err != nil && runtime.GOOS != "windows" {
		f.Close()
		os.Remove(name)
		return "", fmt.Errorf("no se pudo restringir el archivo de token: %w", err)
	}
	if _, err := f.WriteString(token); err != nil {
		f.Close()
		os.Remove(name)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(name)
		return "", err
	}
	return name, nil
}
