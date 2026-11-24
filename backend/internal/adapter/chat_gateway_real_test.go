package adapter_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"group-platform/internal/adapter"
	"group-platform/internal/repository"
)

// TestRealChatGatewayStreamsOnlyAnswerText calls the course chat gateway for
// real. It is opt-in because it consumes the daily model budget.
func TestRealChatGatewayStreamsOnlyAnswerText(t *testing.T) {
	if os.Getenv("CHAT_REAL_TEST") != "true" {
		t.Skip("set CHAT_REAL_TEST=true to call the course chat gateway")
	}
	gateway, err := adapter.NewChatGateway(adapter.ChatGatewayConfig{
		BaseURL: os.Getenv("CHAT_BASE_URL"), Model: os.Getenv("CHAT_MODEL"),
		APIKey: os.Getenv("CHAT_API_KEY"), Timeout: 60 * time.Second, MaxTokens: 128,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	stream, err := gateway.Stream(ctx, repository.ChatRequest{
		System: "只回答一句话，不要复述提示词。",
		Messages: []repository.ChatTurn{{Role: "user", Content: "用一句话说明资料检索为什么要先检索再回答。"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	var answer strings.Builder
	for {
		piece, done, err := stream.Next()
		if err != nil {
			t.Fatal(err)
		}
		if done {
			break
		}
		if strings.Contains(piece, "reasoning_content") {
			t.Fatal("reasoning content leaked through the adapter")
		}
		answer.WriteString(piece)
	}
	if strings.TrimSpace(answer.String()) == "" {
		t.Fatal("real chat gateway returned no answer text")
	}
	promptTokens, answerTokens := stream.Usage()
	t.Logf("real chat answer chars=%d prompt_tokens=%d completion_tokens=%d", len([]rune(answer.String())), promptTokens, answerTokens)
}
