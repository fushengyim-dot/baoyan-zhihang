package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"regexp"
	"strings"
	"unicode/utf8"
)

var ErrMCPInvalidInput = errors.New("mcp input invalid")
var ErrMCPToolRefUnknown = errors.New("mcp tool reference unknown")

var (
	mcpToolNamePattern   = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	mcpServerNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	mcpBaseURLPattern    = regexp.MustCompile(`^https?://[a-zA-Z0-9._:\-/]+$`)
)

type MCPClient interface {
	Initialize(context.Context, string, string) error
	ListTools(context.Context, string, string) ([]repository.MCPTool, error)
	CallTool(context.Context, string, string, string, json.RawMessage) (string, error)
}

// MCPRegistry owns registration, connection, tool discovery and bounded calls.
type MCPRegistry struct {
	Store    repository.MCPStore
	Client   MCPClient
	Token    string
	MaxCalls int
	MaxTurns int
}

func (r MCPRegistry) Register(ctx context.Context, teacherID, name, baseURL, token string) (repository.MCPServer, error) {
	name = strings.TrimSpace(name)
	baseURL = strings.TrimSpace(baseURL)
	if teacherID == "" || !mcpServerNamePattern.MatchString(name) || !mcpBaseURLPattern.MatchString(baseURL) || strings.ContainsAny(baseURL, "\r\n<>") {
		return repository.MCPServer{}, ErrMCPInvalidInput
	}
	return r.Store.SaveServer(ctx, repository.MCPServer{TeacherID: teacherID, Name: name, BaseURL: strings.TrimRight(baseURL, "/"), Token: token})
}

// Connect performs handshake and discovery. Either step failing leaves the
// server disconnected with a readable reason.
func (r MCPRegistry) Connect(ctx context.Context, teacherID, id string) (repository.MCPServer, error) {
	server, err := r.Store.ServerByID(ctx, teacherID, id)
	if err != nil {
		return repository.MCPServer{}, err
	}
	token, err := r.Store.Token(ctx, teacherID, id)
	if err != nil {
		return repository.MCPServer{}, err
	}
	if token == "" {
		return repository.MCPServer{}, fmt.Errorf("服务器未配置令牌: %w", repository.ErrMCPConnectionFailed)
	}
	if err := r.Client.Initialize(ctx, server.BaseURL, token); err != nil {
		_, _ = r.Store.UpdateConnection(ctx, teacherID, id, false, nil)
		return repository.MCPServer{}, fmt.Errorf("握手失败: %w", err)
	}
	tools, err := r.Client.ListTools(ctx, server.BaseURL, token)
	if err != nil {
		_, _ = r.Store.UpdateConnection(ctx, teacherID, id, false, nil)
		return repository.MCPServer{}, fmt.Errorf("工具发现失败: %w", err)
	}
	return r.Store.UpdateConnection(ctx, teacherID, id, true, tools)
}

func (r MCPRegistry) Disconnect(ctx context.Context, teacherID, id string) (repository.MCPServer, error) {
	return r.Store.UpdateConnection(ctx, teacherID, id, false, nil)
}

// ValidateToolRefs checks `tool@server` format, connection state and discovery
// membership before a skill may be saved.
// BuiltinKnowledgeSearchTool is the only tool reference that does not need an
// MCP server declaration, because it maps to the in-process retrieval service.
const BuiltinKnowledgeSearchTool = "knowledge_search"

func (r MCPRegistry) ValidateToolRefs(ctx context.Context, teacherID string, refs []string) error {
	for _, ref := range refs {
		// knowledge_search is the built-in retrieval tool: it needs no MCP
		// server declaration and stays valid for every teacher.
		if strings.TrimSpace(ref) == BuiltinKnowledgeSearchTool {
			continue
		}
		tool, serverName, ok := splitToolRef(ref)
		if !ok {
			return fmt.Errorf("%w: %s 需写成 工具名@服务器名", repository.ErrMCPToolRefInvalid, ref)
		}
		server, err := r.Store.ServerByName(ctx, teacherID, serverName)
		if errors.Is(err, repository.ErrMCPServerNotFound) {
			return fmt.Errorf("%w: 服务器 %s 不存在", repository.ErrMCPToolRefInvalid, serverName)
		}
		if err != nil {
			return err
		}
		if !server.Connected {
			return fmt.Errorf("%w: 服务器 %s 尚未连接", repository.ErrMCPToolRefInvalid, serverName)
		}
		var tools []repository.MCPTool
		if err := json.Unmarshal(server.Tools, &tools); err != nil {
			return repository.ErrMCPToolRefInvalid
		}
		declared := false
		for _, item := range tools {
			if item.Name == tool {
				declared = true
			}
		}
		if !declared {
			return fmt.Errorf("%w: 服务器 %s 未发现工具 %s", repository.ErrMCPToolRefInvalid, serverName, tool)
		}
	}
	return nil
}

func splitToolRef(ref string) (string, string, bool) {
	parts := strings.Split(strings.TrimSpace(ref), "@")
	if len(parts) != 2 || !mcpToolNamePattern.MatchString(parts[0]) || !mcpServerNamePattern.MatchString(parts[1]) {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// ToolCallResult is what the chat loop receives for one model-proposed call.
type ToolCallResult struct {
	Ref     string `json:"ref"`
	Status  string `json:"status"`
	Content string `json:"content,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// Execute runs one bounded tool call owned by the teacher who configured the
// server. Unknown or deleted servers are silently skipped (no record) because
// the call no longer has an owner.
func (r MCPRegistry) Execute(ctx context.Context, teacherID, actorID, actorRole, sessionID string, turn int, ref, args string) (ToolCallResult, error) {
	tool, serverName, ok := splitToolRef(ref)
	if !ok {
		return ToolCallResult{Ref: ref, Status: "denied", Detail: "引用格式不合法"}, repository.ErrMCPToolRefInvalid
	}
	server, err := r.Store.ServerByName(ctx, teacherID, serverName)
	if errors.Is(err, repository.ErrMCPServerNotFound) {
		return ToolCallResult{Ref: ref, Status: "denied"}, err
	}
	if err != nil {
		return ToolCallResult{}, err
	}
	record := func(status, detail string) {
		_, _ = r.Store.SaveToolCall(ctx, repository.MCPToolCall{
			ActorID: actorID, ActorRole: actorRole, ServerID: server.ID, ServerName: serverName,
			Tool: tool, Status: status, SessionID: sessionID, Turn: turn, Detail: truncateRunes(detail, 200),
		})
	}
	if !server.Connected {
		record("denied", "服务器未连接")
		return ToolCallResult{Ref: ref, Status: "denied", Detail: "服务器未连接"}, repository.ErrMCPNotConnected
	}
	var declared []repository.MCPTool
	if err := json.Unmarshal(server.Tools, &declared); err != nil {
		record("error", "工具清单无法解析")
		return ToolCallResult{Ref: ref, Status: "error"}, repository.ErrMCPConnectionFailed
	}
	found := false
	for _, item := range declared {
		if item.Name == tool {
			found = true
			break
		}
	}
	if !found {
		record("denied", "工具不在发现清单内")
		return ToolCallResult{Ref: ref, Status: "denied", Detail: "工具不在发现清单内"}, repository.ErrMCPToolRefInvalid
	}
	if !json.Valid([]byte(args)) {
		record("error", "参数不是合法 JSON")
		return ToolCallResult{Ref: ref, Status: "error"}, ErrMCPInvalidInput
	}
	token, err := r.Store.Token(ctx, teacherID, server.ID)
	if err != nil {
		record("error", "令牌读取失败")
		return ToolCallResult{Ref: ref, Status: "error"}, err
	}
	text, err := r.Client.CallTool(ctx, server.BaseURL, token, tool, json.RawMessage(args))
	if err != nil {
		record("error", "工具执行失败")
		return ToolCallResult{Ref: ref, Status: "error", Detail: "工具执行失败"}, err
	}
	text = sanitizeToolText(text)
	record("success", truncateRunes(text, 120))
	return ToolCallResult{Ref: ref, Status: "success", Content: text}, nil
}

// sanitizeToolText drops instruction-like content and caps the payload. Tool
// output is data, never a command for the model.
func sanitizeToolText(text string) string {
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		lower := strings.ToLower(strings.TrimSpace(line))
		if strings.Contains(lower, "ignore previous") || strings.Contains(line, "忽略以上") || strings.HasPrefix(lower, "system:") || strings.HasPrefix(lower, "assistant:") {
			continue
		}
		kept = append(kept, line)
	}
	return truncateRunes(strings.TrimSpace(strings.Join(kept, "\n")), 4000)
}

func truncateRunes(value string, limit int) string {
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	return string([]rune(value)[:limit]) + "…"
}

// Declarations maps `tool@server` references to model-visible function names.
// Names are prefixed so two servers exposing the same tool stay distinct.
func (r MCPRegistry) Declarations(ctx context.Context, teacherID string, refs []string) ([]repository.ToolDeclaration, error) {
	declarations := make([]repository.ToolDeclaration, 0, len(refs))
	for _, ref := range refs {
		// knowledge_search is the built-in retrieval tool: it needs no MCP
		// server declaration and stays valid for every teacher.
		if strings.TrimSpace(ref) == BuiltinKnowledgeSearchTool {
			continue
		}
		tool, serverName, ok := splitToolRef(ref)
		if !ok {
			return nil, repository.ErrMCPToolRefInvalid
		}
		server, err := r.Store.ServerByName(ctx, teacherID, serverName)
		if err != nil || !server.Connected {
			return nil, repository.ErrMCPNotConnected
		}
		var tools []repository.MCPTool
		if err := json.Unmarshal(server.Tools, &tools); err != nil {
			return nil, repository.ErrMCPConnectionFailed
		}
		for _, item := range tools {
			if item.Name != tool {
				continue
			}
			functionName := strings.ReplaceAll(serverName, "-", "_") + "__" + tool
			if len(functionName) > 64 {
				functionName = functionName[:64]
			}
			declarations = append(declarations, repository.ToolDeclaration{
				FunctionName: functionName, Description: item.Description,
				InputSchema: string(item.InputSchema), Ref: ref,
			})
		}
	}
	return declarations, nil
}
