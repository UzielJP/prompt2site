package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runSession(t *testing.T, inputLines ...string) []Response {
	t.Helper()
	t.Setenv("PROMPT2SITE_DIR", t.TempDir())
	inBuf := bytes.NewBufferString(strings.Join(inputLines, "\n") + "\n")
	var outBuf, errBuf bytes.Buffer

	srv := New(inBuf, &outBuf, &errBuf)
	if err := srv.Run(context.Background()); err != nil {
		t.Fatalf("srv.Run falló: %v", err)
	}

	var responses []Response
	dec := json.NewDecoder(&outBuf)
	for dec.More() {
		var r Response
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("decodificando respuesta JSON-RPC: %v (raw: %s)", err, outBuf.String())
		}
		responses = append(responses, r)
	}
	return responses
}

func TestInitializeAndPing(t *testing.T) {
	resps := runSession(t,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"0.1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
	)
	if len(resps) != 2 {
		t.Fatalf("len(resps) = %d, esperaba 2 (las notificaciones no responden)", len(resps))
	}
	if resps[0].Error != nil {
		t.Fatalf("initialize devolvió error: %+v", resps[0].Error)
	}
	raw, _ := json.Marshal(resps[0].Result)
	if !strings.Contains(string(raw), `"name":"prompt2site"`) || !strings.Contains(string(raw), `"capabilities"`) {
		t.Errorf("respuesta de initialize inesperada: %s", string(raw))
	}
	if resps[1].Error != nil {
		t.Errorf("ping devolvió error: %+v", resps[1].Error)
	}
}

func TestToolsListReturnsSixTools(t *testing.T) {
	resps := runSession(t, `{"jsonrpc":"2.0","id":10,"method":"tools/list"}`)
	if len(resps) != 1 || resps[0].Error != nil {
		t.Fatalf("tools/list falló: %+v", resps)
	}
	raw, _ := json.Marshal(resps[0].Result)
	var parsed struct {
		Tools []ToolDefinition `json:"tools"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Tools) != 6 {
		t.Fatalf("len(Tools) = %d, esperaba 6", len(parsed.Tools))
	}
}

func TestToolsCallListTemplates(t *testing.T) {
	resps := runSession(t, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_templates","arguments":{}}}`)
	if len(resps) != 1 || resps[0].Error != nil {
		t.Fatalf("list_templates falló: %+v", resps)
	}
	raw, _ := json.Marshal(resps[0].Result)
	var toolRes CallToolResult
	if err := json.Unmarshal(raw, &toolRes); err != nil {
		t.Fatal(err)
	}
	if toolRes.IsError || len(toolRes.Content) == 0 {
		t.Fatalf("list_templates devolvió error: %+v", toolRes)
	}
	for _, name := range []string{"file-gallery", "photo-wall", "landing", "docs", "wasm-games"} {
		if !strings.Contains(toolRes.Content[0].Text, name) {
			t.Errorf("falta template %q en list_templates", name)
		}
	}
}

func TestToolsCallInspectScaffoldAndDryRunPublish(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "juego.wasm"), []byte("\x00asm\x01\x00\x00\x00"), 0o644); err != nil {
		t.Fatal(err)
	}
	escapedDir, _ := json.Marshal(dir)

	resps := runSession(t,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"inspect_directory","arguments":{"path":`+string(escapedDir)+`}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"scaffold_site","arguments":{"path":`+string(escapedDir)+`}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"publish_site","arguments":{"path":`+string(escapedDir)+`,"confirm":false}}}`,
	)
	if len(resps) != 3 {
		t.Fatalf("len(resps) = %d, esperaba 3", len(resps))
	}

	// 1. inspect_directory
	raw1, _ := json.Marshal(resps[0].Result)
	if !strings.Contains(string(raw1), "wasm-games") {
		t.Errorf("inspect_directory no sugirió wasm-games: %s", string(raw1))
	}

	// 2. scaffold_site
	if _, err := os.Stat(filepath.Join(dir, "site", "index.html")); err != nil {
		t.Errorf("scaffold_site no generó site/index.html: %v", err)
	}

	// 3. publish_site sin confirm
	raw3, _ := json.Marshal(resps[2].Result)
	var toolRes3 CallToolResult
	if err := json.Unmarshal(raw3, &toolRes3); err != nil {
		t.Fatal(err)
	}
	if len(toolRes3.Content) == 0 || !strings.Contains(toolRes3.Content[0].Text, `"requiresConfirmation": true`) || !strings.Contains(toolRes3.Content[0].Text, `"published": false`) {
		t.Errorf("publish_site sin confirm no devolvió modo resumen: %+v", toolRes3)
	}
}

func TestToolsCallUnknownTool(t *testing.T) {
	resps := runSession(t, `{"jsonrpc":"2.0","id":99,"method":"tools/call","params":{"name":"tool_inexistente","arguments":{}}}`)
	if len(resps) != 1 {
		t.Fatalf("len(resps) = %d, esperaba 1", len(resps))
	}
	if resps[0].Error == nil {
		t.Fatalf("esperaba error JSON-RPC para tool inexistente, obtuvo: %+v", resps[0])
	}
}

func TestMalformedJSONReturnsParseError(t *testing.T) {
	resps := runSession(t, `{json malformado`)
	if len(resps) != 1 {
		t.Fatalf("len(resps) = %d, esperaba 1", len(resps))
	}
	if resps[0].Error == nil || resps[0].Error.Code != ErrCodeParseError {
		t.Fatalf("esperaba error -32700 (Parse error), obtuvo: %+v", resps[0].Error)
	}
}
