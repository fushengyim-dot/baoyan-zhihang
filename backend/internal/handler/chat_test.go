package handler

import (
	"context"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type chatHandlerAccounts struct{}

func (chatHandlerAccounts) Actor(_ context.Context, token string) (string, string, error) {
	switch token {
	case "student-token":
		return "student-1", "student", nil
	case "teacher-token":
		return "teacher-1", "teacher", nil
	}
	return "", "", errors.New("account unknown")
}

type chatHandlerStore struct{ messages []repository.ChatMessage }

func (s *chatHandlerStore) CreateSession(_ context.Context, student, title string) (repository.ChatSession, error) {
	return repository.ChatSession{ID: "session-1", StudentID: student, Title: title}, nil
}
func (s *chatHandlerStore) SessionsByStudent(context.Context, string, int) ([]repository.ChatSession, error) {
	return nil, nil
}
func (s *chatHandlerStore) SessionByID(_ context.Context, student, id string) (repository.ChatSession, error) {
	if id != "session-1" || student != "student-1" {
		return repository.ChatSession{}, repository.ErrChatSessionNotFound
	}
	return repository.ChatSession{ID: id, StudentID: student}, nil
}
func (s *chatHandlerStore) AppendMessage(_ context.Context, message repository.ChatMessage) (repository.ChatMessage, error) {
	message.ID = "message-1"
	s.messages = append(s.messages, message)
	return message, nil
}
func (s *chatHandlerStore) MessagesBySession(context.Context, string, string, int) ([]repository.ChatMessage, error) {
	return nil, nil
}

type chatHandlerAssistant struct{}

func (chatHandlerAssistant) SavePrompt(context.Context, string, string) (repository.AssistantPrompt, error) {
	return repository.AssistantPrompt{Version: 1}, nil
}
func (chatHandlerAssistant) ActivePrompt(context.Context, string) (repository.AssistantPrompt, error) {
	return repository.AssistantPrompt{Version: 1, Body: "只按资料回答"}, nil
}
func (chatHandlerAssistant) CurrentPrompt(context.Context) (repository.AssistantPrompt, error) {
	return repository.AssistantPrompt{Version: 1, Body: "只按资料回答"}, nil
}
func (chatHandlerAssistant) SaveSkill(context.Context, repository.AssistantSkill) (repository.AssistantSkill, error) {
	return repository.AssistantSkill{Name: "解题引导"}, nil
}
func (chatHandlerAssistant) TeacherSkills(context.Context, string) ([]repository.AssistantSkill, error) {
	return nil, nil
}
func (chatHandlerAssistant) ActiveGuidanceSkill(context.Context, string) (repository.AssistantSkill, error) {
	return repository.AssistantSkill{Name: "解题引导", Body: "先问思路"}, nil
}
func (chatHandlerAssistant) CurrentGuidance(context.Context) (repository.AssistantSkill, error) {
	return repository.AssistantSkill{Name: "解题引导", Body: "先问思路"}, nil
}

type chatHandlerGateway struct{ calls int }

func (g *chatHandlerGateway) Stream(context.Context, repository.ChatRequest) (repository.ChatStream, error) {
	g.calls++
	return &chatHandlerStream{}, nil
}

type chatHandlerStream struct{ done bool }

func (s *chatHandlerStream) Next() (string, bool, error) {
	if s.done {
		return "", true, nil
	}
	s.done = true
	return "先看[1]。", false, nil
}
func (s *chatHandlerStream) Usage() (int, int) { return 10, 5 }
func (s *chatHandlerStream) Close() error      { return nil }

func chatHandlerFixture() http.Handler {
	chat := service.Chat{
		Sessions: &chatHandlerStore{}, Assistant: chatHandlerAssistant{},
		Retrieval: service.KnowledgeRetrieval{Chunks: handlerChunks{}},
		Gateway:   &chatHandlerGateway{}, MaxTokens: 128,
	}
	return WithChat(http.NotFoundHandler(), chatHandlerAccounts{}, chat, chatHandlerAssistant{}, nil)
}

type handlerChunks struct{}

func (handlerChunks) ReplaceDocumentChunks(context.Context, repository.KnowledgeDocument, []repository.KnowledgeChunk) error {
	return nil
}
func (handlerChunks) MarkChunkStatus(context.Context, string, string, string) error { return nil }
func (handlerChunks) DeactivateDocument(context.Context, string) error              { return nil }
func (handlerChunks) KeywordSearch(context.Context, []string, string, int) ([]repository.KnowledgeHit, error) {
	return nil, nil
}
func (handlerChunks) ChunkByID(context.Context, []string, string) (repository.KnowledgeChunk, error) {
	return repository.KnowledgeChunk{ChunkID: "chunk-1", Title: "招生通知", Text: "九月面试", IndexStatus: repository.ChunkStatusReady}, nil
}
func (handlerChunks) ActiveChunkCount(context.Context, string) (int, error) { return 1, nil }

func TestChatStreamRequiresBearer(t *testing.T) {
	handler := chatHandlerFixture()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/sessions/session-1/messages", strings.NewReader(`{"question":"面试安排"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d, want 401 without token", recorder.Code)
	}
}

func TestChatStreamEmitsMetaBeforeAnswerAndDone(t *testing.T) {
	handler := chatHandlerFixture()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/sessions/session-1/messages", strings.NewReader(`{"question":"面试安排"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer student-token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
		t.Fatalf("content-type=%q", got)
	}
	frames := strings.Split(strings.TrimSpace(recorder.Body.String()), "\n\n")
	if len(frames) < 2 {
		t.Fatalf("frames=%q", recorder.Body.String())
	}
	var meta service.ChatEvent
	if err := json.Unmarshal([]byte(strings.TrimPrefix(frames[0], "data: ")), &meta); err != nil {
		t.Fatal(err)
	}
	if meta.Type != "meta" || meta.Meta == nil || !meta.Meta.EvidenceMissing {
		t.Fatalf("first frame must be meta with evidence_missing: %+v", meta)
	}
	if strings.Contains(recorder.Body.String(), "reasoning") {
		t.Fatalf("reasoning content leaked into stream")
	}
}

func TestChatTeacherPromptRejectsStudentRole(t *testing.T) {
	handler := chatHandlerFixture()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/teacher/assistant/prompt", strings.NewReader(`{"body":"新提示词"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer student-token")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status=%d, want 403 for student", recorder.Code)
	}
}

func TestOpenAPIIsServedAndCoversStreaming(t *testing.T) {
	handler := WithOpenAPI(http.NotFoundHandler())
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "/api/v1/chat/sessions/{session_id}/messages") {
		t.Fatalf("openapi status=%d", recorder.Code)
	}
	docs := httptest.NewRecorder()
	handler.ServeHTTP(docs, httptest.NewRequest(http.MethodGet, "/docs", nil))
	if docs.Code != http.StatusOK || !strings.Contains(docs.Body.String(), "swagger") {
		t.Fatalf("docs status=%d", docs.Code)
	}
}
