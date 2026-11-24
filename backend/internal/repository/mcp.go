package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrMCPServerNotFound   = errors.New("mcp server not found")
	ErrMCPNotConnected     = errors.New("mcp server not connected")
	ErrMCPToolRefInvalid   = errors.New("mcp tool reference invalid")
	ErrMCPConnectionFailed = errors.New("mcp connection failed")
)

// MCPServer is a teacher-registered tool service. The bearer token stays
// server-side; the API only exposes HasToken.
type MCPServer struct {
	ID          string          `json:"id"`
	TeacherID   string          `json:"-"`
	Name        string          `json:"name"`
	BaseURL     string          `json:"base_url"`
	Token       string          `json:"-"`
	HasToken    bool            `json:"has_token"`
	Connected   bool            `json:"connected"`
	Tools       json.RawMessage `json:"tools"`
	ConnectedAt *time.Time      `json:"connected_at,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

type MCPTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// MCPToolCall is one append-only invocation record answering what/who/where/when.
type MCPToolCall struct {
	ID         string    `json:"id"`
	ActorID    string    `json:"actor_id"`
	ActorRole  string    `json:"actor_role"`
	ServerID   string    `json:"server_id"`
	ServerName string    `json:"server_name"`
	Tool       string    `json:"tool"`
	Status     string    `json:"status"`
	SessionID  string    `json:"session_id"`
	Turn       int       `json:"turn"`
	Detail     string    `json:"detail"`
	CreatedAt  time.Time `json:"created_at"`
}

// MCPStore persists registrations, tool lists and call records.
type MCPStore interface {
	SaveServer(context.Context, MCPServer) (MCPServer, error)
	ServersByTeacher(context.Context, string) ([]MCPServer, error)
	ServerByID(context.Context, string, string) (MCPServer, error)
	ServerByName(context.Context, string, string) (MCPServer, error)
	UpdateConnection(context.Context, string, string, bool, []MCPTool) (MCPServer, error)
	DeleteServer(context.Context, string, string) error
	SaveToolCall(context.Context, MCPToolCall) (MCPToolCall, error)
	ToolCallsByTeacher(context.Context, string, int) ([]MCPToolCall, error)
	Token(context.Context, string, string) (string, error)
}
