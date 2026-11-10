package tunnel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestNamedEmitsFixedURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("PROMPT2SITE_FAKE_CLOUDFLARED", "1")
	t.Setenv("PROMPT2SITE_FAKE_MODE", "named")
	t.Setenv("PROMPT2SITE_FAKE_URL", srv.URL)

	n := &Named{
		Binary:     os.Args[0],
		PrefixArgs: []string{"-test.run=TestFakeCloudflared"},
		Token:      "token-secreto-de-prueba",
		PublicURL:  srv.URL,
		Client:     srv.Client(),
	}
	events := make(chan Event, 16)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- n.Run(ctx, 18080, events) }()

	ev := recv(t, events, EventURLReady)
	if ev.URL != srv.URL {
		t.Fatalf("URL = %q", ev.URL)
	}
	ev = recv(t, events, EventReady)
	if ev.URL != srv.URL {
		t.Fatalf("Ready URL = %q", ev.URL)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Run no terminó al cancelar")
	}
}

// TestNamedTokenNotInArgs verifica que el token viaja por --token-file y
// NUNCA aparece en la línea de comandos del proceso hijo.
func TestNamedTokenNotInArgs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))
	t.Cleanup(srv.Close)
	argsFile := filepath.Join(t.TempDir(), "args.txt")
	t.Setenv("PROMPT2SITE_FAKE_CLOUDFLARED", "1")
	t.Setenv("PROMPT2SITE_FAKE_MODE", "named")
	t.Setenv("PROMPT2SITE_FAKE_ARGS_FILE", argsFile)

	const token = "token-super-secreto-123456"
	n := &Named{
		Binary:     os.Args[0],
		PrefixArgs: []string{"-test.run=TestFakeCloudflared"},
		Token:      token,
		PublicURL:  srv.URL,
		Client:     srv.Client(),
	}
	events := make(chan Event, 16)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- n.Run(ctx, 18081, events) }()
	recv(t, events, EventURLReady)
	// Esperamos a que el proceso hijo haya iniciado y escrito argsFile antes de cancelar
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(argsFile); err == nil {
			break
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Run no terminó al cancelar")
	}

	data, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	args := string(data)
	if strings.Contains(args, token) {
		t.Fatalf("el token apareció en argv del proceso hijo: %q", args)
	}
	if !strings.Contains(args, "--token-file") {
		t.Fatalf("no se usó --token-file: %q", args)
	}
	// El archivo de token era legible y se elimina al terminar Run.
	tokenFile := ""
	for _, line := range strings.Split(args, "\n") {
		if i := strings.Index(line, "prompt2site-token-"); i >= 0 {
			tokenFile = line[i:]
		}
	}
	if tokenFile == "" {
		t.Fatalf("no se encontró el archivo de token en argv: %q", args)
	}
	if _, err := os.Stat(tokenFile); !os.IsNotExist(err) {
		t.Fatalf("el archivo de token debería haberse eliminado (err=%v)", err)
	}
}

func TestNamedRequiresTokenAndURL(t *testing.T) {
	n := &Named{Binary: "x"}
	if err := n.Run(context.Background(), 18082, nil); err == nil || !strings.Contains(err.Error(), "token") {
		t.Fatalf("err = %v", err)
	}
	n = &Named{Binary: "x", Token: "x"}
	if err := n.Run(context.Background(), 18082, nil); err == nil || !strings.Contains(err.Error(), "URL") {
		t.Fatalf("err = %v", err)
	}
}

func TestWriteTokenFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("0600 se verifica solo en Unix")
	}
	p, err := writeTokenFile("secreto")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(p)
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos = %o, esperaba 600", fi.Mode().Perm())
	}
	data, err := os.ReadFile(p)
	if err != nil || string(data) != "secreto" {
		t.Fatalf("contenido = %q (err %v)", data, err)
	}
}
