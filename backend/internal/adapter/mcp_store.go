package adapter

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"time"

	"github.com/google/uuid"
)

// MCPStore persists registrations in MySQL. Tool tokens are stored encrypted
// with a key that lives only in the process environment.
type MCPStore struct {
	DB       *sql.DB
	TokenKey []byte
}

func (s MCPStore) cipher() (cipher.AEAD, error) {
	key := s.TokenKey
	if len(key) != 32 {
		if raw, err := hex.DecodeString(string(key)); err == nil && len(raw) == 32 {
			key = raw
		}
	}
	if len(key) != 32 {
		return nil, errors.New("mcp token key unavailable")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func (s MCPStore) encrypt(token string) ([]byte, error) {
	if token == "" {
		return nil, nil
	}
	aead, err := s.cipher()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return append(nonce, aead.Seal(nil, nonce, []byte(token), nil)...), nil
}

func (s MCPStore) decrypt(blob []byte) (string, error) {
	if len(blob) == 0 {
		return "", nil
	}
	aead, err := s.cipher()
	if err != nil {
		return "", err
	}
	nonce := blob[:aead.NonceSize()]
	body := blob[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, body, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (s MCPStore) SaveServer(ctx context.Context, server repository.MCPServer) (repository.MCPServer, error) {
	if s.DB == nil || server.TeacherID == "" || server.Name == "" || server.BaseURL == "" {
		return repository.MCPServer{}, repository.ErrMCPServerNotFound
	}
	cipherText, err := s.encrypt(server.Token)
	if err != nil {
		return repository.MCPServer{}, err
	}
	server.ID = uuid.NewString()
	server.CreatedAt = time.Now().UTC()
	server.HasToken = cipherText != nil
	server.Connected = false
	if _, err := s.DB.ExecContext(ctx, `INSERT INTO mcp_servers(id, teacher_id, name, base_url, token_cipher, has_token, connected, tools, created_at) VALUES(?,?,?,?,?,?,0,'[]',?)`, server.ID, server.TeacherID, server.Name, server.BaseURL, cipherText, server.HasToken, server.CreatedAt); err != nil {
		return repository.MCPServer{}, fmt.Errorf("insert mcp server: %w", err)
	}
	server.Tools = json.RawMessage("[]")
	return server, nil
}

func (s MCPStore) ServersByTeacher(ctx context.Context, teacherID string) ([]repository.MCPServer, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, teacher_id, name, base_url, has_token, connected, tools, connected_at, created_at FROM mcp_servers WHERE teacher_id=? ORDER BY created_at DESC`, teacherID)
	if err != nil {
		return nil, fmt.Errorf("list mcp servers: %w", err)
	}
	defer rows.Close()
	var out []repository.MCPServer
	for rows.Next() {
		var server repository.MCPServer
		var tools string
		var connectedAt sql.NullTime
		if err := rows.Scan(&server.ID, &server.TeacherID, &server.Name, &server.BaseURL, &server.HasToken, &server.Connected, &tools, &connectedAt, &server.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan mcp server: %w", err)
		}
		server.Tools = json.RawMessage(tools)
		if connectedAt.Valid {
			server.ConnectedAt = &connectedAt.Time
		}
		out = append(out, server)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate mcp servers: %w", err)
	}
	return out, nil
}

func (s MCPStore) ServerByID(ctx context.Context, teacherID, id string) (repository.MCPServer, error) {
	var server repository.MCPServer
	var tools string
	var connectedAt sql.NullTime
	err := s.DB.QueryRowContext(ctx, `SELECT id, teacher_id, name, base_url, has_token, connected, tools, connected_at, created_at FROM mcp_servers WHERE id=? AND teacher_id=?`, id, teacherID).
		Scan(&server.ID, &server.TeacherID, &server.Name, &server.BaseURL, &server.HasToken, &server.Connected, &tools, &connectedAt, &server.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.MCPServer{}, repository.ErrMCPServerNotFound
	}
	if err != nil {
		return repository.MCPServer{}, fmt.Errorf("read mcp server: %w", err)
	}
	server.Tools = json.RawMessage(tools)
	if connectedAt.Valid {
		server.ConnectedAt = &connectedAt.Time
	}
	return server, nil
}

func (s MCPStore) ServerByName(ctx context.Context, teacherID, name string) (repository.MCPServer, error) {
	var server repository.MCPServer
	var tools string
	var connectedAt sql.NullTime
	err := s.DB.QueryRowContext(ctx, `SELECT id, teacher_id, name, base_url, has_token, connected, tools, connected_at, created_at FROM mcp_servers WHERE teacher_id=? AND name=?`, teacherID, name).
		Scan(&server.ID, &server.TeacherID, &server.Name, &server.BaseURL, &server.HasToken, &server.Connected, &tools, &connectedAt, &server.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.MCPServer{}, repository.ErrMCPServerNotFound
	}
	if err != nil {
		return repository.MCPServer{}, fmt.Errorf("read mcp server by name: %w", err)
	}
	server.Tools = json.RawMessage(tools)
	if connectedAt.Valid {
		server.ConnectedAt = &connectedAt.Time
	}
	return server, nil
}

func (s MCPStore) UpdateConnection(ctx context.Context, teacherID, id string, connected bool, tools []repository.MCPTool) (repository.MCPServer, error) {
	server, err := s.ServerByID(ctx, teacherID, id)
	if err != nil {
		return repository.MCPServer{}, err
	}
	raw, err := json.Marshal(tools)
	if err != nil {
		return repository.MCPServer{}, fmt.Errorf("encode mcp tools: %w", err)
	}
	var connectedAt any
	if connected {
		now := time.Now().UTC()
		connectedAt = now
		server.ConnectedAt = &now
	}
	if !connected {
		raw = []byte("[]")
		server.ConnectedAt = nil
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE mcp_servers SET connected=?, tools=?, connected_at=? WHERE id=? AND teacher_id=?`, connected, string(raw), connectedAt, id, teacherID); err != nil {
		return repository.MCPServer{}, fmt.Errorf("update mcp connection: %w", err)
	}
	server.Connected = connected
	server.Tools = json.RawMessage(raw)
	return server, nil
}

func (s MCPStore) DeleteServer(ctx context.Context, teacherID, id string) error {
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM mcp_servers WHERE id=? AND teacher_id=?`, id, teacherID); err != nil {
		return fmt.Errorf("delete mcp server: %w", err)
	}
	return nil
}

func (s MCPStore) SaveToolCall(ctx context.Context, call repository.MCPToolCall) (repository.MCPToolCall, error) {
	call.ID = uuid.NewString()
	call.CreatedAt = time.Now().UTC()
	if _, err := s.DB.ExecContext(ctx, `INSERT INTO mcp_tool_calls(id, actor_id, actor_role, server_id, server_name, tool, status, session_id, turn, detail, created_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		call.ID, call.ActorID, call.ActorRole, nullIfEmpty(call.ServerID), call.ServerName, call.Tool, call.Status, nullIfEmpty(call.SessionID), call.Turn, call.Detail, call.CreatedAt); err != nil {
		return repository.MCPToolCall{}, fmt.Errorf("insert mcp tool call: %w", err)
	}
	return call, nil
}

func (s MCPStore) ToolCallsByTeacher(ctx context.Context, teacherID string, limit int) ([]repository.MCPToolCall, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id, actor_id, actor_role, COALESCE(server_id,''), server_name, tool, status, COALESCE(session_id,''), turn, detail, created_at FROM mcp_tool_calls WHERE actor_id=? OR server_id IN (SELECT id FROM mcp_servers WHERE teacher_id=?) ORDER BY created_at DESC LIMIT ?`, teacherID, teacherID, limit)
	if err != nil {
		return nil, fmt.Errorf("list mcp tool calls: %w", err)
	}
	defer rows.Close()
	var out []repository.MCPToolCall
	for rows.Next() {
		var call repository.MCPToolCall
		if err := rows.Scan(&call.ID, &call.ActorID, &call.ActorRole, &call.ServerID, &call.ServerName, &call.Tool, &call.Status, &call.SessionID, &call.Turn, &call.Detail, &call.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan mcp tool call: %w", err)
		}
		out = append(out, call)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate mcp tool calls: %w", err)
	}
	return out, nil
}

// Token returns the decrypted token for outbound calls. It is never exposed by
// any API handler.
func (s MCPStore) Token(ctx context.Context, teacherID, id string) (string, error) {
	var blob []byte
	if err := s.DB.QueryRowContext(ctx, `SELECT token_cipher FROM mcp_servers WHERE id=? AND teacher_id=?`, id, teacherID).Scan(&blob); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", repository.ErrMCPServerNotFound
		}
		return "", fmt.Errorf("read mcp token: %w", err)
	}
	return s.decrypt(blob)
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
