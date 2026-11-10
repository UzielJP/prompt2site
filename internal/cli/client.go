package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"prompt2site/internal/state"
)

// daemonInfo replica el contenido de <estado>/daemon.json.
type daemonInfo struct {
	PID   int    `json:"pid"`
	Port  int    `json:"port"`
	Token string `json:"token"`
}

// daemonClient habla con la API local del demonio.
type daemonClient struct {
	base  string
	token string
	http  *http.Client
}

func newDaemonClient(info *daemonInfo) *daemonClient {
	return &daemonClient{
		base:  fmt.Sprintf("http://127.0.0.1:%d", info.Port),
		token: info.Token,
		http:  &http.Client{Timeout: 30 * time.Second},
	}
}

// do ejecuta una llamada a la API y decodifica resp. En error HTTP, err
// lleva el mensaje del demonio.
func (c *daemonClient) do(method, path string, req, resp any) (int, error) {
	var body io.Reader
	if req != nil {
		data, err := json.Marshal(req)
		if err != nil {
			return 0, err
		}
		body = bytes.NewReader(data)
	}
	hr, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		return 0, err
	}
	hr.Header.Set("X-Prompt2site-Token", c.token)
	if req != nil {
		hr.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(hr)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	if res.StatusCode >= 300 {
		return res.StatusCode, fmt.Errorf("demonio: %s", errMsg(data))
	}
	if resp != nil && len(data) > 0 {
		if err := json.Unmarshal(data, resp); err != nil {
			return res.StatusCode, err
		}
	}
	return res.StatusCode, nil
}

func errMsg(data []byte) string {
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(data, &e) == nil && e.Error != "" {
		return e.Error
	}
	return strings.TrimSpace(string(data))
}

func loadDaemonInfo() (*daemonInfo, error) {
	dir, err := state.Dir()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "daemon.json"))
	if err != nil {
		return nil, err
	}
	var info daemonInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

func (info *daemonInfo) alive() bool {
	client := newDaemonClient(info)
	client.http.Timeout = 2 * time.Second
	var out map[string]any
	status, err := client.do(http.MethodGet, "/health", nil, &out)
	return err == nil && status == http.StatusOK
}

// ensureDaemon devuelve un cliente al demonio; si no hay uno vivo, lo lanza
// despegado y espera a que responda.
func (c *ctx) ensureDaemon() (*daemonClient, error) {
	if info, err := loadDaemonInfo(); err == nil && info.alive() {
		return newDaemonClient(info), nil
	}
	exe, err := resolveDaemonBinary()
	if err != nil {
		return nil, err
	}
	if err := startDetached(exe, "daemon"); err != nil {
		return nil, fmt.Errorf("no se pudo lanzar el demonio: %w", err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		info, err := loadDaemonInfo()
		if err == nil && info.alive() {
			return newDaemonClient(info), nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("el demonio no arrancó (probá `prompt2site daemon` en una terminal)")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// resolveDaemonBinary devuelve el ejecutable con el que se debe lanzar el
// demonio. Si el usuario o agente invocó `go run ./cmd/prompt2site`, el binario
// vive en un directorio temporal `go-build*` que Go elimina al salir: en ese
// caso lo copiamos a <stateDir>/bin/ para que el demonio persista en disco.
func resolveDaemonBinary() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	base := filepath.Base(exe)
	if strings.HasSuffix(base, ".test") || strings.HasSuffix(base, ".test.exe") {
		return exe, nil
	}
	if strings.Contains(exe, "go-build") {
		if dir, err := state.Dir(); err == nil {
			binDir := filepath.Join(dir, "bin")
			if os.MkdirAll(binDir, 0o755) == nil {
				dstName := "prompt2site"
				if strings.HasSuffix(strings.ToLower(base), ".exe") {
					dstName = "prompt2site.exe"
				}
				dst := filepath.Join(binDir, dstName)
				if copyFileExec(exe, dst) == nil {
					return dst, nil
				}
			}
		}
	}
	return exe, nil
}

func copyFileExec(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}
