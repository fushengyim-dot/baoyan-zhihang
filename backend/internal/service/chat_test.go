package service

import (
	"context"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"strings"
	"sync"
	"testing"
)

type chatFakeChunks struct{ hits []repository.KnowledgeHit }

func (f chatFakeChunks) ReplaceDocumentChunks(context.Context, repository.KnowledgeDocument, []repository.KnowledgeChunk) error {
	return nil
}
func (f chatFakeChunks) MarkChunkStatus(context.Context, string, string, string) error { return nil }
func (f chatFakeChunks) DeactivateDocument(context.Context, string) error              { return nil }
func (f chatFakeChunks) KeywordSearch(context.Context, []string, string, int) ([]repository.KnowledgeHit, error) {
	return f.hits, nil
}
func (f chatFakeChunks) ChunkByID(context.Context, []string, string) (repository.KnowledgeChunk, error) {
	return repository.KnowledgeChunk{}, repository.ErrNotFound
}
func (f chatFakeChunks) ActiveChunkCount(context.Context, string) (int, error) {
	return len(f.hits), nil
}

type chatFakeStore struct {
	mu       sync.Mutex
	sessions map[string]repository.ChatSession
	messages []repository.ChatMessage
}

func newChatFakeStore() *chatFakeStore {
	return &chatFakeStore{sessions: map[string]repository.ChatSession{}}
}
func (s *chatFakeStore) CreateSession(_ context.Context, student, title string) (repository.ChatSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session := repository.ChatSession{ID: "session-1", StudentID: student, Title: title}
	s.sessions[session.ID] = session
	return session, nil
}
func (s *chatFakeStore) SessionsByStudent(context.Context, string, int) ([]repository.ChatSession, error) {
	return nil, nil
}
func (s *chatFakeStore) SessionByID(_ context.Context, student, id string) (repository.ChatSession, error) {
	session, ok := s.sessions[id]
	if !ok || session.StudentID != student {
		return repository.ChatSession{}, repository.ErrChatSessionNotFound
	}
	return session, nil
}
func (s *chatFakeStore) AppendMessage(_ context.Context, message repository.ChatMessage) (repository.ChatMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	message.ID = "message-" + string(rune('0'+len(s.messages)))
	message.Sequence = len(s.messages) + 1
	s.messages = append(s.messages, message)
	return message, nil
}
func (s *chatFakeStore) MessagesBySession(_ context.Context, student, id string, _ int) ([]repository.ChatMessage, error) {
	if _, err := s.SessionByID(context.Background(), student, id); err != nil {
		return nil, err
	}
	return append([]repository.ChatMessage{}, s.messages...), nil
}

type chatFakeAssistant struct{}

func (chatFakeAssistant) SavePrompt(context.Context, string, string) (repository.AssistantPrompt, error) {
	return repository.AssistantPrompt{}, nil
}
func (chatFakeAssistant) ActivePrompt(context.Context, string) (repository.AssistantPrompt, error) {
	return repository.AssistantPrompt{Version: 2, Body: "只按资料回答"}, nil
}
func (chatFakeAssistant) CurrentPrompt(context.Context) (repository.AssistantPrompt, error) {
	return repository.AssistantPrompt{Version: 2, Body: "只按资料回答"}, nil
}
func (chatFakeAssistant) SaveSkill(context.Context, repository.AssistantSkill) (repository.AssistantSkill, error) {
	return repository.AssistantSkill{}, nil
}
func (chatFakeAssistant) TeacherSkills(context.Context, string) ([]repository.AssistantSkill, error) {
	return nil, nil
}
func (chatFakeAssistant) ActiveGuidanceSkill(context.Context, string) (repository.AssistantSkill, error) {
	return repository.AssistantSkill{Name: "解题引导", Body: "先问思路"}, nil
}
func (chatFakeAssistant) CurrentGuidance(context.Context) (repository.AssistantSkill, error) {
	return repository.AssistantSkill{Name: "解题引导", Body: "先问思路"}, nil
}

type chatFakeGateway struct {
	calls int
	text  []string
}

func (g *chatFakeGateway) Stream(context.Context, repository.ChatRequest) (repository.ChatStream, error) {
	g.calls++
	return &chatFakeStream{parts: g.text}, nil
}

type chatFakeStream struct {
	parts []string
	index int
}

func (s *chatFakeStream) Next() (string, bool, error) {
	if s.index >= len(s.parts) {
		return "", true, nil
	}
	part := s.parts[s.index]
	s.index++
	return part, false, nil
}
func (s *chatFakeStream) Usage() (int, int) { return 120, 30 }
func (s *chatFakeStream) Close() error      { return nil }

func chatFixture(t *testing.T, hits []repository.KnowledgeHit, gateway repository.ChatGateway) (Chat, *chatFakeStore) {
	t.Helper()
	store := newChatFakeStore()
	_, _ = store.CreateSession(context.Background(), "student-1", "会话")
	chunks := chatFakeChunks{hits: hits}
	return Chat{
		Sessions: store, Assistant: chatFakeAssistant{},
		Retrieval: KnowledgeRetrieval{Chunks: chunks, VectorEnabled: false},
		Gateway:   gateway, MaxTokens: 256,
	}, store
}

func TestChatSkipsModelWhenNoEvidence(t *testing.T) {
	gateway := &chatFakeGateway{text: []string{"不该出现"}}
	chat, _ := chatFixture(t, nil, gateway)
	var events []ChatEvent
	err := chat.Answer(context.Background(), "student-1", "session-1", "面试怎么安排", func(event ChatEvent) error {
		events = append(events, event)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if gateway.calls != 0 {
		t.Fatalf("gateway calls=%d, want 0 when no evidence", gateway.calls)
	}
	if len(events) < 2 || events[0].Type != "meta" || events[0].Meta == nil || !events[0].Meta.EvidenceMissing {
		t.Fatalf("meta event missing evidence flag: %+v", events)
	}
	if !strings.Contains(events[1].Delta, "没有找到") {
		t.Fatalf("refusal text=%q", events[1].Delta)
	}
	if len(events[0].Meta.Citations) != 0 {
		t.Fatalf("citations=%v, want empty", events[0].Meta.Citations)
	}
}

func TestChatStreamsAnswerWithOrderedCitations(t *testing.T) {
	hits := []repository.KnowledgeHit{{Chunk: repository.KnowledgeChunk{
		ChunkID: "chunk-1", DocumentID: "doc-1", Title: "招生通知", HeadingPath: "面试安排",
		Sequence: 2, Text: "学院一般在九月组织线上面试。", StartChar: 10, EndChar: 30,
	}, Score: 0.61, Retrievers: []string{"keyword"}}}
	gateway := &chatFakeGateway{text: []string{"先看", "[1] 的时间安排。"}}
	chat, store := chatFixture(t, hits, gateway)
	var events []ChatEvent
	if err := chat.Answer(context.Background(), "student-1", "session-1", "面试什么时候", func(event ChatEvent) error {
		events = append(events, event)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if gateway.calls != 1 {
		t.Fatalf("gateway calls=%d", gateway.calls)
	}
	if events[0].Type != "meta" || len(events[0].Meta.Citations) != 1 {
		t.Fatalf("meta=%+v", events[0])
	}
	if events[0].Meta.Citations[0].Ordinal != 1 || events[0].Meta.Citations[0].Title != "招生通知" {
		t.Fatalf("citation=%+v", events[0].Meta.Citations[0])
	}
	var body strings.Builder
	for _, event := range events {
		if event.Type == "delta" {
			body.WriteString(event.Delta)
		}
	}
	if body.String() != "先看[1] 的时间安排。" {
		t.Fatalf("body=%q", body.String())
	}
	if events[len(events)-1].Type != "done" || events[len(events)-1].Done.EvidenceCount != 1 {
		t.Fatalf("done=%+v", events[len(events)-1])
	}
	stored := store.messages[len(store.messages)-1]
	if stored.Role != "assistant" || stored.Status != "ok" {
		t.Fatalf("stored=%+v", stored)
	}
	var citations []SearchCitation
	if err := json.Unmarshal(stored.Citations, &citations); err != nil || len(citations) != 1 || citations[0].Ordinal != 1 {
		t.Fatalf("stored citations=%s err=%v", stored.Citations, err)
	}
}

func TestChatRejectsForeignSessionBeforeAnyModelCall(t *testing.T) {
	gateway := &chatFakeGateway{}
	chat, _ := chatFixture(t, nil, gateway)
	err := chat.Answer(context.Background(), "student-2", "session-1", "面试什么时候", nil)
	if !errors.Is(err, ErrChatSessionNotFound) {
		t.Fatalf("err=%v", err)
	}
	if gateway.calls != 0 {
		t.Fatalf("gateway calls=%d", gateway.calls)
	}
}

func TestChatSystemPromptKeepsCitationsInsideEvidence(t *testing.T) {
	prompt := buildChatSystemPrompt("只按资料回答", "先问思路", []SearchCitation{{Ordinal: 1, Title: "招生通知", HeadingPath: "面试安排", Excerpt: "学院九月面试"}})
	for _, want := range []string{"只能依据", "编号必须", "引导型", "不要复述", "[1] 《招生通知》"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q: %s", want, prompt)
		}
	}
	if strings.Contains(prompt, "最终答案") == false {
		t.Fatalf("prompt must forbid final answers")
	}
}
