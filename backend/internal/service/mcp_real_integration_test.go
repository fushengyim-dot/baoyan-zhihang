package service_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"
	"time"

	"group-platform/internal/adapter"
	"group-platform/internal/service"
)

// TestRealMCPHostFlow connects the host registry to a running campus-tools
// service over HTTP. It exercises handshake, discovery, ref validation and a
// recorded tool call without any in-process shortcut.
func TestRealMCPHostFlow(t *testing.T) {
	baseURL := os.Getenv("MCP_TEST_URL")
	dsn := os.Getenv("MCP_TEST_DSN")
	token := os.Getenv("MCP_TEST_TOKEN")
	if baseURL == "" || dsn == "" || token == "" {
		t.Skip("set MCP_TEST_URL, MCP_TEST_DSN and MCP_TEST_TOKEN to run the host flow")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := adapter.MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := adapter.MCPStore{DB: db, TokenKey: []byte(os.Getenv("MCP_TEST_KEY"))}
	registry := service.MCPRegistry{Store: store, Client: adapter.NewMCPClient(10 * time.Second), Token: token, MaxCalls: 2, MaxTurns: 1}
	name := "campus-tools"
	if suffix := os.Getenv("MCP_TEST_SUFFIX"); suffix != "" {
		name = "campus-tools-" + suffix
	}
	server, err := registry.Register(ctx, "teacher-real", name, baseURL, token)
	if err != nil {
		t.Fatal(err)
	}
	connected, err := registry.Connect(ctx, "teacher-real", server.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !connected.Connected {
		t.Fatal("server not marked connected")
	}
	var tools []map[string]any
	if err := jsonUnmarshal(connected.Tools, &tools); err != nil || len(tools) != 2 {
		t.Fatalf("tools=%v err=%v", connected.Tools, err)
	}
	if err := registry.ValidateToolRefs(ctx, "teacher-real", []string{"formula_hint@" + name}); err != nil {
		t.Fatal(err)
	}
	result, err := registry.Execute(ctx, "teacher-real", "student-real", "student", "session-real", 1, "formula_hint@"+name, `{"topic":"weighted_gpa"}`)
	if err != nil || result.Status != "success" || result.Content == "" {
		t.Fatalf("execute result=%+v err=%v", result, err)
	}
	calls, err := store.ToolCallsByTeacher(ctx, "teacher-real", 10)
	if err != nil || len(calls) == 0 {
		t.Fatalf("calls=%+v err=%v", calls, err)
	}
	if _, err := registry.Disconnect(ctx, "teacher-real", server.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Execute(ctx, "teacher-real", "student-real", "student", "session-real", 2, "formula_hint@"+name, `{}`); err == nil {
		t.Fatal("disconnected server still executed")
	}
}

func jsonUnmarshal(raw []byte, out any) error {
	return json.Unmarshal(raw, out)
}
