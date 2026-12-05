package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// BearerToken accepts the lesson-5 token form and falls back to the browser
// cookie so the same API works from Swagger, scripts and the UI.
func BearerToken(r *http.Request) string {
	if header := strings.TrimSpace(r.Header.Get("Authorization")); header != "" {
		if len(header) > 7 && strings.EqualFold(header[:7], "bearer ") {
			return strings.TrimSpace(header[7:])
		}
		return ""
	}
	if cookie, err := r.Cookie("n3_session"); err == nil {
		return cookie.Value
	}
	return ""
}

// chatAccounts resolves a bearer/cookie token to an account id and role.
type chatAccounts interface {
	Actor(context.Context, string) (string, string, error)
}

// WithChat mounts the lesson-5 assistant APIs: teacher prompts and skills,
// student sessions, and the streaming answer endpoint.
func WithChat(next http.Handler, accounts chatAccounts, chat service.Chat, assistant repository.AssistantStore, registry *service.MCPRegistry, loggers ...*slog.Logger) http.Handler {
	var logger *slog.Logger
	if len(loggers) > 0 {
		logger = loggers[0]
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case path == "/api/v1/teacher/assistant/prompt", path == "/api/v1/teacher/assistant/skills",
			strings.HasPrefix(path, "/api/v1/chat/sessions"):
		default:
			next.ServeHTTP(w, r)
			return
		}
		started := time.Now()
		status := &n3StatusWriter{ResponseWriter: w}
		w = status
		defer func() {
			if len(loggers) > 0 && loggers[0] != nil {
				loggers[0].Info("request", "module", "http", "request_id", w.Header().Get("X-Request-ID"), "method", r.Method, "route", "chat", "status", status.status, "duration_ms", time.Since(started).Milliseconds())
			}
		}()
		if r.URL.RawQuery != "" {
			n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
			return
		}
		token := BearerToken(r)
		if token == "" {
			n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			return
		}
		actor, role, err := accounts.Actor(r.Context(), token)
		if err != nil {
			n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			return
		}
		handleChatRoute(w, r, actor, role, chat, assistant, registry, status, logger)
	})
}

func handleChatRoute(w http.ResponseWriter, r *http.Request, actor, role string, chat service.Chat, assistant repository.AssistantStore, registry *service.MCPRegistry, status *n3StatusWriter, logger *slog.Logger) {
	path := r.URL.Path
	switch {
	case path == "/api/v1/teacher/assistant/prompt":
		if role != "teacher" {
			n3JSON(w, http.StatusForbidden, "FORBIDDEN", nil)
			return
		}
		switch r.Method {
		case http.MethodGet:
			prompt, err := assistant.ActivePrompt(r.Context(), actor)
			if errors.Is(err, repository.ErrChatMessageNotFound) {
				n3JSON(w, http.StatusOK, "OK", map[string]any{"prompt": nil})
				return
			}
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			n3JSON(w, http.StatusOK, "OK", map[string]any{"prompt": prompt})
		case http.MethodPut:
			var in struct {
				Body string `json:"body"`
			}
			if !n3Decode(w, r, &in) || strings.TrimSpace(in.Body) == "" || utf8.RuneCountInString(in.Body) > 4000 {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			prompt, err := assistant.SavePrompt(r.Context(), actor, strings.TrimSpace(in.Body))
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			n3JSON(w, http.StatusOK, "OK", prompt)
		default:
			w.Header().Set("Allow", "GET, PUT")
			n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
		}
	case path == "/api/v1/teacher/assistant/skills":
		if role != "teacher" {
			n3JSON(w, http.StatusForbidden, "FORBIDDEN", nil)
			return
		}
		switch r.Method {
		case http.MethodGet:
			skills, err := assistant.TeacherSkills(r.Context(), actor)
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			if skills == nil {
				skills = []repository.AssistantSkill{}
			}
			n3JSON(w, http.StatusOK, "OK", map[string]any{"items": skills})
		case http.MethodPost:
			var in struct {
				Name        string          `json:"name"`
				Category    string          `json:"category"`
				Description string          `json:"description"`
				Body        string          `json:"body"`
				Tools       json.RawMessage `json:"tools"`
			}
			if !n3Decode(w, r, &in) || !validSkillInput(in.Name, in.Category, in.Body) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			if len(in.Tools) > 0 && registry != nil {
				var refs []string
				if err := json.Unmarshal(in.Tools, &refs); err != nil {
					n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
					return
				}
				if err := registry.ValidateToolRefs(r.Context(), actor, refs); err != nil {
					n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", map[string]string{"reason": err.Error()})
					return
				}
			}
			skill, err := assistant.SaveSkill(r.Context(), repository.AssistantSkill{
				TeacherID: actor, Name: in.Name, Category: in.Category,
				Description: strings.TrimSpace(in.Description), Body: strings.TrimSpace(in.Body), Tools: in.Tools,
			})
			if errors.Is(err, repository.ErrAssistantSkillInvalid) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			n3JSON(w, http.StatusCreated, "OK", skill)
		default:
			w.Header().Set("Allow", "GET, POST")
			n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
		}
	case path == "/api/v1/chat/sessions":
		if role != "student" && role != "teacher" {
			n3JSON(w, http.StatusForbidden, "FORBIDDEN", nil)
			return
		}
		switch r.Method {
		case http.MethodGet:
			sessions, err := chat.Sessions.SessionsByStudent(r.Context(), actor, 20)
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			if sessions == nil {
				sessions = []repository.ChatSession{}
			}
			n3JSON(w, http.StatusOK, "OK", map[string]any{"items": sessions})
		case http.MethodPost:
			var in struct {
				Title string `json:"title"`
			}
			if !n3Decode(w, r, &in) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			title := strings.TrimSpace(in.Title)
			if title == "" {
				title = "新会话"
			}
			if utf8.RuneCountInString(title) > 120 {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			session, err := chat.Sessions.CreateSession(r.Context(), actor, title)
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			n3JSON(w, http.StatusCreated, "OK", session)
		default:
			w.Header().Set("Allow", "GET, POST")
			n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
		}
	case strings.HasPrefix(path, "/api/v1/chat/sessions/"):
		if role != "student" && role != "teacher" {
			n3JSON(w, http.StatusForbidden, "FORBIDDEN", nil)
			return
		}
		rest := strings.TrimPrefix(path, "/api/v1/chat/sessions/")
		parts := strings.Split(rest, "/")
		if len(parts) == 1 && parts[0] != "" && r.Method == http.MethodGet {
			session, err := chat.Sessions.SessionByID(r.Context(), actor, parts[0])
			if errors.Is(err, repository.ErrChatSessionNotFound) {
				n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
				return
			}
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			n3JSON(w, http.StatusOK, "OK", session)
			return
		}
		if len(parts) == 2 && parts[0] != "" && parts[1] == "messages" {
			if r.Method == http.MethodGet {
				messages, err := chat.Sessions.MessagesBySession(r.Context(), actor, parts[0], 50)
				if errors.Is(err, repository.ErrChatSessionNotFound) {
					n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
					return
				}
				if err != nil {
					n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
					return
				}
				if messages == nil {
					messages = []repository.ChatMessage{}
				}
				n3JSON(w, http.StatusOK, "OK", map[string]any{"items": messages})
				return
			}
			if r.Method == http.MethodPost {
				streamChatAnswer(w, r, actor, parts[0], chat, logger)
				return
			}
			w.Header().Set("Allow", "GET, POST")
			n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
			return
		}
		n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
	default:
		n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
	}
}

func validSkillInput(name, category, body string) bool {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 64 || strings.ContainsAny(name, " \t\n/@") {
		return false
	}
	if !utf8.ValidString(body) || strings.TrimSpace(body) == "" || utf8.RuneCountInString(body) > 4000 {
		return false
	}
	switch category {
	case "", "guidance", "grading", "explanation":
		return true
	}
	return false
}

func streamChatAnswer(w http.ResponseWriter, r *http.Request, actor, sessionID string, chat service.Chat, logger *slog.Logger) {
	var in struct {
		Question string `json:"question"`
	}
	if !n3Decode(w, r, &in) {
		n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	writeEvent := func(event service.ChatEvent) error {
		payload, err := json.Marshal(event)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(w, "data: "+string(payload)+"\n\n"); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}
	var auditSkill, auditTokens string
	auditEmit := func(event service.ChatEvent) error {
		if event.Meta != nil && len(event.Meta.Skills) > 0 {
			auditSkill = event.Meta.Skills[0]
		}
		if event.Done != nil {
			auditTokens = fmt.Sprintf("%d+%d", event.Done.PromptTokens, event.Done.AnswerTokens)
		}
		return writeEvent(event)
	}
	err := chat.Answer(r.Context(), actor, sessionID, in.Question, auditEmit)
	if logger != nil {
		result := "success"
		if err != nil {
			result = "failed"
		}
		logger.Info("audit",
			"module", "audit",
			"actor", actor,
			"action", "chat.message",
			"target", "session",
			"result", result,
			"skill", auditSkill,
			"tokens", auditTokens,
			"session", sessionID,
		)
	}
	if err != nil && logger != nil {
		logger.Error("chat answer failed", "module", "chat", "error", err.Error(), "session", sessionID)
	}
	if err == nil {
		return
	}
	switch {
	case errors.Is(err, service.ErrChatInvalidQuestion):
		_ = writeEvent(service.ChatEvent{Type: "error", Error: "问句不合法：请填写 1–400 字。"})
	case errors.Is(err, service.ErrChatSessionNotFound):
		_ = writeEvent(service.ChatEvent{Type: "error", Error: "会话不存在或不属于当前账号。"})
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		_ = writeEvent(service.ChatEvent{Type: "error", Error: "请求已取消。"})
	default:
		_ = writeEvent(service.ChatEvent{Type: "error", Error: "回答服务暂时不可用，请稍后重试。"})
	}
}
