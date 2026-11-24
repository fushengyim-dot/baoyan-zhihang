package adapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"time"

	"github.com/google/uuid"
)

// AssistantStore persists teacher prompts and skills in MySQL.
type AssistantStore struct{ DB *sql.DB }

func (s AssistantStore) SavePrompt(ctx context.Context, teacherID, body string) (repository.AssistantPrompt, error) {
	if s.DB == nil || teacherID == "" || body == "" {
		return repository.AssistantPrompt{}, repository.ErrAssistantSkillInvalid
	}
	var version int
	if err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0)+1 FROM assistant_prompts WHERE teacher_id=?`, teacherID).Scan(&version); err != nil {
		return repository.AssistantPrompt{}, fmt.Errorf("read prompt version: %w", err)
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return repository.AssistantPrompt{}, fmt.Errorf("begin prompt save: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE assistant_prompts SET active=0 WHERE teacher_id=?`, teacherID); err != nil {
		return repository.AssistantPrompt{}, fmt.Errorf("deactivate prompt: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO assistant_prompts(id, teacher_id, version, body, created_at, active) VALUES(?,?,?,?,?,1)`, id, teacherID, version, body, now); err != nil {
		return repository.AssistantPrompt{}, fmt.Errorf("insert prompt: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return repository.AssistantPrompt{}, fmt.Errorf("commit prompt save: %w", err)
	}
	return repository.AssistantPrompt{ID: id, TeacherID: teacherID, Version: version, Body: body, CreatedAt: now}, nil
}

func (s AssistantStore) ActivePrompt(ctx context.Context, teacherID string) (repository.AssistantPrompt, error) {
	var p repository.AssistantPrompt
	err := s.DB.QueryRowContext(ctx, `SELECT id, teacher_id, version, body, created_at FROM assistant_prompts WHERE teacher_id=? AND active=1 ORDER BY version DESC LIMIT 1`, teacherID).
		Scan(&p.ID, &p.TeacherID, &p.Version, &p.Body, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.AssistantPrompt{}, repository.ErrChatMessageNotFound
	}
	if err != nil {
		return repository.AssistantPrompt{}, fmt.Errorf("read active prompt: %w", err)
	}
	return p, nil
}

func (s AssistantStore) SaveSkill(ctx context.Context, skill repository.AssistantSkill) (repository.AssistantSkill, error) {
	if s.DB == nil || skill.TeacherID == "" || skill.Name == "" || skill.Body == "" {
		return repository.AssistantSkill{}, repository.ErrAssistantSkillInvalid
	}
	if skill.Tools == nil {
		skill.Tools = json.RawMessage("[]")
	}
	var version int
	if err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0)+1 FROM assistant_skills WHERE teacher_id=? AND name=?`, skill.TeacherID, skill.Name).Scan(&version); err != nil {
		return repository.AssistantSkill{}, fmt.Errorf("read skill version: %w", err)
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return repository.AssistantSkill{}, fmt.Errorf("begin skill save: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE assistant_skills SET active=0 WHERE teacher_id=? AND name=?`, skill.TeacherID, skill.Name); err != nil {
		return repository.AssistantSkill{}, fmt.Errorf("deactivate skill: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO assistant_skills(id, teacher_id, name, category, description, body, tools, version, active, created_at) VALUES(?,?,?,?,?,?,?,?,1,?)`, id, skill.TeacherID, skill.Name, skill.Category, skill.Description, skill.Body, string(skill.Tools), version, now); err != nil {
		return repository.AssistantSkill{}, fmt.Errorf("insert skill: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return repository.AssistantSkill{}, fmt.Errorf("commit skill save: %w", err)
	}
	skill.ID = id
	skill.Version = version
	skill.Active = true
	return skill, nil
}

func (s AssistantStore) TeacherSkills(ctx context.Context, teacherID string) ([]repository.AssistantSkill, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, teacher_id, name, category, description, body, tools, version, active FROM assistant_skills WHERE teacher_id=? ORDER BY name, version DESC`, teacherID)
	if err != nil {
		return nil, fmt.Errorf("list skills: %w", err)
	}
	defer rows.Close()
	var out []repository.AssistantSkill
	for rows.Next() {
		var skill repository.AssistantSkill
		var tools string
		if err := rows.Scan(&skill.ID, &skill.TeacherID, &skill.Name, &skill.Category, &skill.Description, &skill.Body, &tools, &skill.Version, &skill.Active); err != nil {
			return nil, fmt.Errorf("scan skill: %w", err)
		}
		skill.Tools = json.RawMessage(tools)
		out = append(out, skill)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate skills: %w", err)
	}
	return out, nil
}

func (s AssistantStore) ActiveGuidanceSkill(ctx context.Context, teacherID string) (repository.AssistantSkill, error) {
	var skill repository.AssistantSkill
	var tools string
	var active bool
	err := s.DB.QueryRowContext(ctx, `SELECT id, teacher_id, name, category, description, body, tools, version, active FROM assistant_skills WHERE teacher_id=? AND category='guidance' AND active=1 ORDER BY version DESC LIMIT 1`, teacherID).
		Scan(&skill.ID, &skill.TeacherID, &skill.Name, &skill.Category, &skill.Description, &skill.Body, &tools, &skill.Version, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.AssistantSkill{}, repository.ErrAssistantSkillInvalid
	}
	if err != nil {
		return repository.AssistantSkill{}, fmt.Errorf("read guidance skill: %w", err)
	}
	skill.Tools = json.RawMessage(tools)
	skill.Active = active
	return skill, nil
}

// ChatStore persists sessions and messages.
type ChatStore struct{ DB *sql.DB }

func (s ChatStore) CreateSession(ctx context.Context, studentID, title string) (repository.ChatSession, error) {
	if s.DB == nil || studentID == "" {
		return repository.ChatSession{}, repository.ErrChatSessionNotFound
	}
	now := time.Now().UTC()
	session := repository.ChatSession{ID: uuid.NewString(), StudentID: studentID, Title: title, CreatedAt: now, UpdatedAt: now}
	if _, err := s.DB.ExecContext(ctx, `INSERT INTO chat_sessions(id, student_id, title, created_at, updated_at) VALUES(?,?,?,?,?)`, session.ID, studentID, title, now, now); err != nil {
		return repository.ChatSession{}, fmt.Errorf("insert chat session: %w", err)
	}
	return session, nil
}

func (s ChatStore) SessionsByStudent(ctx context.Context, studentID string, limit int) ([]repository.ChatSession, error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id, student_id, title, created_at, updated_at FROM chat_sessions WHERE student_id=? ORDER BY updated_at DESC, id DESC LIMIT ?`, studentID, limit)
	if err != nil {
		return nil, fmt.Errorf("list chat sessions: %w", err)
	}
	defer rows.Close()
	var out []repository.ChatSession
	for rows.Next() {
		var session repository.ChatSession
		if err := rows.Scan(&session.ID, &session.StudentID, &session.Title, &session.CreatedAt, &session.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan chat session: %w", err)
		}
		out = append(out, session)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chat sessions: %w", err)
	}
	return out, nil
}

func (s ChatStore) SessionByID(ctx context.Context, studentID, id string) (repository.ChatSession, error) {
	var session repository.ChatSession
	err := s.DB.QueryRowContext(ctx, `SELECT id, student_id, title, created_at, updated_at FROM chat_sessions WHERE id=? AND student_id=?`, id, studentID).
		Scan(&session.ID, &session.StudentID, &session.Title, &session.CreatedAt, &session.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.ChatSession{}, repository.ErrChatSessionNotFound
	}
	if err != nil {
		return repository.ChatSession{}, fmt.Errorf("read chat session: %w", err)
	}
	return session, nil
}

func (s ChatStore) AppendMessage(ctx context.Context, message repository.ChatMessage) (repository.ChatMessage, error) {
	if s.DB == nil || message.SessionID == "" || message.Role == "" {
		return repository.ChatMessage{}, repository.ErrChatMessageNotFound
	}
	if message.Citations == nil {
		message.Citations = json.RawMessage("[]")
	}
	var sequence int
	if err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(sequence),0)+1 FROM chat_messages WHERE session_id=?`, message.SessionID).Scan(&sequence); err != nil {
		return repository.ChatMessage{}, fmt.Errorf("read message sequence: %w", err)
	}
	now := time.Now().UTC()
	message.ID = uuid.NewString()
	message.Sequence = sequence
	message.CreatedAt = now
	if _, err := s.DB.ExecContext(ctx, `INSERT INTO chat_messages(id, session_id, sequence, role, body, citations, status, created_at) VALUES(?,?,?,?,?,?,?,?)`, message.ID, message.SessionID, sequence, message.Role, message.Body, string(message.Citations), message.Status, now); err != nil {
		return repository.ChatMessage{}, fmt.Errorf("insert chat message: %w", err)
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE chat_sessions SET updated_at=? WHERE id=?`, now, message.SessionID); err != nil {
		return repository.ChatMessage{}, fmt.Errorf("touch chat session: %w", err)
	}
	return message, nil
}

func (s ChatStore) MessagesBySession(ctx context.Context, studentID, sessionID string, limit int) ([]repository.ChatMessage, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if _, err := (ChatStore{DB: s.DB}).SessionByID(ctx, studentID, sessionID); err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id, session_id, sequence, role, body, citations, status, created_at FROM chat_messages WHERE session_id=? ORDER BY sequence ASC LIMIT ?`, sessionID, limit)
	if err != nil {
		return nil, fmt.Errorf("list chat messages: %w", err)
	}
	defer rows.Close()
	var out []repository.ChatMessage
	for rows.Next() {
		var message repository.ChatMessage
		var citations string
		if err := rows.Scan(&message.ID, &message.SessionID, &message.Sequence, &message.Role, &message.Body, &citations, &message.Status, &message.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan chat message: %w", err)
		}
		message.Citations = json.RawMessage(citations)
		out = append(out, message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chat messages: %w", err)
	}
	return out, nil
}

// CurrentPrompt returns the most recently saved active prompt across teachers,
// so every student sees the same classroom configuration.
func (s AssistantStore) CurrentPrompt(ctx context.Context) (repository.AssistantPrompt, error) {
	var p repository.AssistantPrompt
	err := s.DB.QueryRowContext(ctx, `SELECT id, teacher_id, version, body, created_at FROM assistant_prompts WHERE active=1 ORDER BY created_at DESC, version DESC LIMIT 1`).
		Scan(&p.ID, &p.TeacherID, &p.Version, &p.Body, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.AssistantPrompt{}, repository.ErrChatMessageNotFound
	}
	if err != nil {
		return repository.AssistantPrompt{}, fmt.Errorf("read current prompt: %w", err)
	}
	return p, nil
}

// CurrentGuidance returns the most recently saved active guidance skill.
func (s AssistantStore) CurrentGuidance(ctx context.Context) (repository.AssistantSkill, error) {
	var skill repository.AssistantSkill
	var tools string
	var active bool
	err := s.DB.QueryRowContext(ctx, `SELECT id, teacher_id, name, category, description, body, tools, version, active FROM assistant_skills WHERE active=1 AND category='guidance' ORDER BY created_at DESC, version DESC LIMIT 1`).
		Scan(&skill.ID, &skill.TeacherID, &skill.Name, &skill.Category, &skill.Description, &skill.Body, &tools, &skill.Version, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.AssistantSkill{}, repository.ErrAssistantSkillInvalid
	}
	if err != nil {
		return repository.AssistantSkill{}, fmt.Errorf("read current guidance: %w", err)
	}
	skill.Tools = json.RawMessage(tools)
	skill.Active = active
	return skill, nil
}
