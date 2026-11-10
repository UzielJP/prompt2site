package tunnel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestLHRURLRegex verifica el patrón contra el formato real de localhost.run.
func TestLHRURLRegex(t *testing.T) {
	line := "https://ab12-cd34.lhr.life tunneled with tls termination, https://ab12-cd34.lhr.life"
	got := lhrURLRe.FindString(line)
	if got != "https://ab12-cd34.lhr.life" {
		t.Fatalf("FindString = %q", got)
	}
}

// TestSSHURLAndDomainChange: el túnel ssh emite la URL y, cuando
// localhost.run cambia el dominio, emite la URL nueva (reconexión).
func TestSSHURLAndDomainChange(t *testing.T) {
	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("uno"))
	}))
	t.Cleanup(srv1.Close)
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("dos"))
	}))
	t.Cleanup(srv2.Close)

	t.Setenv("PROMPT2SITE_FAKE_CLOUDFLARED", "1")
	t.Setenv("PROMPT2SITE_FAKE_MODE", "ssh")
	t.Setenv("PROMPT2SITE_FAKE_URL", srv1.URL)
	t.Setenv("PROMPT2SITE_FAKE_URL2", srv2.URL)

	s := &SSH{
		Binary:     os.Args[0],
		PrefixArgs: []string{"-test.run=TestFakeCloudflared", "--"},
		Client:     srv1.Client(),
		URLPattern: regexp.MustCompile(`http://127\.0\.0\.1:\d+`),
	}
	events := make(chan Event, 16)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx, 18090, events) }()

	ev := recv(t, events, EventURLReady)
	if ev.URL != srv1.URL {
		t.Fatalf("URL1 = %q", ev.URL)
	}
	recv(t, events, EventReady)
	// El dominio cambia: debe llegar un EventURLReady nuevo con la URL 2.
	ev = recv(t, events, EventURLReady)
	if ev.URL != srv2.URL {
		t.Fatalf("URL2 = %q", ev.URL)
	}
	recv(t, events, EventReady)

	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Run no terminó al cancelar")
	}
}

func TestSSHMissingBinary(t *testing.T) {
	s := &SSH{Binary: "no-existe-ssh-xyz"}
	if err := s.Run(context.Background(), 18091, nil); err == nil || !strings.Contains(err.Error(), "no se pudo lanzar") {
		t.Fatalf("err = %v", err)
	}
}
