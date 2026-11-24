package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrChatSessionNotFound   = errors.New("chat session not found")
	ErrChatMessageNotFound   = errors.New("chat message not found")
	ErrAssistantSkillInvalid = errors.New("assistant skill invalid")
)

// AssistantPrompt is one versioned teacher-owned system prompt.
type AssistantPrompt struct {
	ID        string    `json:"id"`
	TeacherID string    `json:"-"`
	Version   int       `json:"version"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// AssistantSkill is a guided-practice skill the model may follow. Tools are
// declared but only knowledge search is executed by this lesson.
type AssistantSkill struct {
	ID          string          `json:"id"`
	TeacherID   string          `json:"-"`
	Name        string          `json:"name"`
	Category    string          `json:"category"`
	Description string          `json:"description"`
	Body        string          `json:"body"`
	Tools       json.RawMessage `json:"tools"`
	Version     int             `json:"version"`
	Active      bool            `json:"active"`
}

// ChatSession is a student-owned conversation.
type ChatSession struct {
	ID        string    `json:"id"`
	StudentID string    `json:"-"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ChatMessage is one stored turn. Citations keeps the exact numbering that was
// shown to the student so later reads cannot drift from the answer.
type ChatMessage struct {
	ID        string          `json:"id"`
	SessionID string          `json:"session_id"`
	Sequence  int             `json:"sequence"`
	Role      string          `json:"role"`
	Body      string          `json:"body"`
	Citations json.RawMessage `json:"citations"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
}

// AssistantStore persists teacher prompts and skills.
type AssistantStore interface {
	SavePrompt(context.Context, string, string) (AssistantPrompt, error)
	ActivePrompt(context.Context, string) (AssistantPrompt, error)
	CurrentPrompt(context.Context) (AssistantPrompt, error)
	SaveSkill(context.Context, AssistantSkill) (AssistantSkill, error)
	TeacherSkills(context.Context, string) ([]AssistantSkill, error)
	ActiveGuidanceSkill(context.Context, string) (AssistantSkill, error)
	CurrentGuidance(context.Context) (AssistantSkill, error)
}

// ChatStore persists sessions and messages.
type ChatStore interface {
	CreateSession(context.Context, string, string) (ChatSession, error)
	SessionsByStudent(context.Context, string, int) ([]ChatSession, error)
	SessionByID(context.Context, string, string) (ChatSession, error)
	AppendMessage(context.Context, ChatMessage) (ChatMessage, error)
	MessagesBySession(context.Context, string, string, int) ([]ChatMessage, error)
}

// ChatGateway streams an answer from the course chat model.
type ChatGateway interface {
	Stream(context.Context, ChatRequest) (ChatStream, error)
}

// ChatRequest is the provider-neutral request handed to the gateway.
type ChatRequest struct {
	System    string
	Messages  []ChatTurn
	MaxTokens int
}

type ChatTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ToolDeclaration is one model-visible tool derived from a connected MCP server.
type ToolDeclaration struct {
	FunctionName string `json:"function_name"`
	Description  string `json:"description"`
	InputSchema  string `json:"input_schema"`
	Ref          string `json:"ref"`
}

// ProposedToolCall is a model decision that the host still has to validate and
// execute.
type ProposedToolCall struct {
	FunctionName string `json:"function_name"`
	Arguments    string `json:"arguments"`
	Ref          string `json:"ref"`
}

// ChatPlanner asks the model to choose tools. Execution stays on the host.
type ChatPlanner interface {
	Plan(context.Context, ChatRequest, []ToolDeclaration) ([]ProposedToolCall, error)
}

// ChatStream yields answer text. Reasoning content is never exposed.
type ChatStream interface {
	Next() (string, bool, error)
	Usage() (int, int)
	Close() error
}
