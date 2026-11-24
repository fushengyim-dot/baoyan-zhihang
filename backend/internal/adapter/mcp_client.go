package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"io"
	"net/http"
	"strings"
	"time"
)

// MCPClient is a minimal JSON-RPC 2.0 client for POST /mcp tool services.
type MCPClient struct {
	client *http.Client
}

func NewMCPClient(timeout time.Duration) *MCPClient {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &MCPClient{client: &http.Client{Timeout: timeout}}
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcEnvelope struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *MCPClient) call(ctx context.Context, baseURL, token, method string, params any) (json.RawMessage, error) {
	body, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: 1, Method: method, Params: params})
	if err != nil {
		return nil, repository.ErrMCPConnectionFailed
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/mcp"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, repository.ErrMCPConnectionFailed
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mcp request failed: %w", repository.ErrMCPConnectionFailed)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, repository.ErrMCPConnectionFailed
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("mcp rejected the token: %w", repository.ErrMCPConnectionFailed)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mcp returned %d: %w", resp.StatusCode, repository.ErrMCPConnectionFailed)
	}
	var envelope rpcEnvelope
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return nil, errors.New("mcp returned a non-JSON-RPC body")
	}
	if envelope.Error != nil {
		return nil, fmt.Errorf("mcp %s error %d: %s", method, envelope.Error.Code, envelope.Error.Message)
	}
	return envelope.Result, nil
}

func (c *MCPClient) Initialize(ctx context.Context, baseURL, token string) error {
	result, err := c.call(ctx, baseURL, token, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "campusclaw-host", "version": "0.0.2"},
	})
	if err != nil {
		return err
	}
	var out struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name string `json:"name"`
		} `json:"serverInfo"`
	}
	if err := json.Unmarshal(result, &out); err != nil || out.ProtocolVersion == "" {
		return errors.New("mcp initialize result is incomplete")
	}
	return nil
}

func (c *MCPClient) ListTools(ctx context.Context, baseURL, token string) ([]repository.MCPTool, error) {
	result, err := c.call(ctx, baseURL, token, "tools/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var out struct {
		Tools []struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			InputSchema json.RawMessage `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(result, &out); err != nil {
		return nil, errors.New("mcp tools/list result is invalid")
	}
	items := make([]repository.MCPTool, 0, len(out.Tools))
	for _, item := range out.Tools {
		if item.Name == "" || item.Description == "" || len(item.InputSchema) == 0 {
			return nil, errors.New("mcp tool declaration is incomplete")
		}
		items = append(items, repository.MCPTool{Name: item.Name, Description: item.Description, InputSchema: item.InputSchema})
	}
	return items, nil
}

func (c *MCPClient) CallTool(ctx context.Context, baseURL, token, name string, args json.RawMessage) (string, error) {
	result, err := c.call(ctx, baseURL, token, "tools/call", map[string]any{"name": name, "arguments": json.RawMessage(args)})
	if err != nil {
		return "", err
	}
	var out struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(result, &out); err != nil {
		return "", errors.New("mcp tools/call result is invalid")
	}
	if out.IsError {
		return "", errors.New("mcp tool reported an error")
	}
	var texts []string
	for _, item := range out.Content {
		if item.Type == "text" && item.Text != "" {
			texts = append(texts, item.Text)
		}
	}
	if len(texts) == 0 {
		return "", errors.New("mcp tool returned no text content")
	}
	return strings.Join(texts, "\n"), nil
}
