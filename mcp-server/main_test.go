package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func call(t *testing.T, mux *http.ServeMux, method string, params any, token string) (int, response) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, req)
	var out response
	if recorder.Code == http.StatusOK {
		_ = json.Unmarshal(recorder.Body.Bytes(), &out)
	} else {
		_ = json.Unmarshal(recorder.Body.Bytes(), &out)
	}
	return recorder.Code, out
}

func TestHandshakeAndToolDiscovery(t *testing.T) {
	mux := newMux("test-token")
	status, out := call(t, mux, "initialize", map[string]any{}, "test-token")
	if status != 200 || out.Error != nil {
		t.Fatalf("initialize status=%d err=%v", status, out.Error)
	}
	result := out.Result.(map[string]any)
	if result["protocolVersion"] != "2024-11-05" {
		t.Fatalf("protocol=%v", result["protocolVersion"])
	}
	status, out = call(t, mux, "tools/list", map[string]any{}, "test-token")
	list := out.Result.(map[string]any)["tools"].([]any)
	names := map[string]bool{}
	for _, item := range list {
		names[item.(map[string]any)["name"].(string)] = true
	}
	if status != 200 || !names["formula_hint"] || !names["unit_convert"] {
		t.Fatalf("tools=%v", names)
	}
}

func TestToolCallsReturnText(t *testing.T) {
	mux := newMux("test-token")
	status, out := call(t, mux, "tools/call", map[string]any{"name": "formula_hint", "arguments": map[string]any{"topic": "weighted_gpa", "knowns": []string{"credits"}}}, "test-token")
	if status != 200 || out.Error != nil {
		t.Fatalf("status=%d err=%v", status, out.Error)
	}
	content := out.Result.(map[string]any)["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if text == "" || !bytes.Contains([]byte(text), []byte("不代替你")) {
		t.Fatalf("hint text=%q", text)
	}
	status, out = call(t, mux, "tools/call", map[string]any{"name": "unit_convert", "arguments": map[string]any{"value": 10, "from_unit": "km", "to_unit": "mile"}}, "test-token")
	if status != 200 || out.Error != nil {
		t.Fatalf("convert status=%d err=%v", status, out.Error)
	}
}

func TestUnauthorizedMissingOrWrongToken(t *testing.T) {
	mux := newMux("test-token")
	if status, _ := call(t, mux, "tools/list", map[string]any{}, ""); status != http.StatusUnauthorized {
		t.Fatalf("missing token status=%d", status)
	}
	if status, _ := call(t, mux, "tools/list", map[string]any{}, "wrong"); status != http.StatusUnauthorized {
		t.Fatalf("wrong token status=%d", status)
	}
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, req)
	if recorder.Code != 200 {
		t.Fatalf("health=%d", recorder.Code)
	}
}

func TestReadableJSONRPCErrors(t *testing.T) {
	mux := newMux("test-token")
	_, out := call(t, mux, "tools/nope", map[string]any{}, "test-token")
	if out.Error == nil || out.Error.Code != -32601 {
		t.Fatalf("unknown method err=%v", out.Error)
	}
	_, out = call(t, mux, "tools/call", map[string]any{"name": "unit_convert", "arguments": map[string]any{"value": 1, "from_unit": "usd", "to_unit": "cny"}}, "test-token")
	if out.Error == nil || out.Error.Code != -32602 {
		t.Fatalf("bad args err=%v", out.Error)
	}
}
