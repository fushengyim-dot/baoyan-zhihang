package adapter

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"group-platform/internal/repository"
)

// ChatGateway calls an OpenAI-compatible chat completions endpoint and exposes
// only answer text: provider reasoning fields are never surfaced.
type ChatGateway struct {
	baseURL, model, apiKey string
	client                 *http.Client
	maxTokens              int
}

type ChatGatewayConfig struct {
	BaseURL   string
	Model     string
	APIKey    string
	Timeout   time.Duration
	MaxTokens int
}

func NewChatGateway(c ChatGatewayConfig) (*ChatGateway, error) {
	if strings.TrimSpace(c.BaseURL) == "" || strings.TrimSpace(c.Model) == "" || strings.TrimSpace(c.APIKey) == "" {
		return nil, errors.New("chat gateway configuration is incomplete")
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	maxTokens := c.MaxTokens
	if maxTokens < 1 || maxTokens > 4096 {
		maxTokens = 512
	}
	return &ChatGateway{
		baseURL: strings.TrimRight(c.BaseURL, "/"), model: c.Model, apiKey: c.APIKey,
		client: &http.Client{Timeout: timeout}, maxTokens: maxTokens,
	}, nil
}

func (g *ChatGateway) Stream(ctx context.Context, in repository.ChatRequest) (repository.ChatStream, error) {
	messages := make([]map[string]string, 0, len(in.Messages)+1)
	if strings.TrimSpace(in.System) != "" {
		messages = append(messages, map[string]string{"role": "system", "content": in.System})
	}
	for _, turn := range in.Messages {
		messages = append(messages, map[string]string{"role": turn.Role, "content": turn.Content})
	}
	maxTokens := in.MaxTokens
	if maxTokens < 1 || maxTokens > g.maxTokens {
		maxTokens = g.maxTokens
	}
	body, err := json.Marshal(map[string]any{
		"model": g.model, "messages": messages, "stream": true,
		"max_tokens": maxTokens, "stream_options": map[string]bool{"include_usage": true},
	})
	if err != nil {
		return nil, errors.New("could not prepare chat request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("could not prepare chat request")
	}
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chat gateway request failed: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return nil, errors.New("chat gateway rejected the credential")
		}
		return nil, fmt.Errorf("chat gateway returned %d", resp.StatusCode)
	}
	return &chatSSEStream{body: resp.Body, scanner: bufio.NewScanner(resp.Body)}, nil
}

type chatSSEStream struct {
	body       io.ReadCloser
	scanner    *bufio.Scanner
	done       bool
	prompt     int
	completion int
	usageSeen  bool
}

type chatChunk struct {
	Choices []struct {
		Delta struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

func (s *chatSSEStream) Next() (string, bool, error) {
	if s.done {
		return "", true, nil
	}
	for s.scanner.Scan() {
		line := strings.TrimSpace(s.scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			s.done = true
			return "", true, nil
		}
		var chunk chatChunk
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		if chunk.Usage != nil {
			s.prompt = chunk.Usage.PromptTokens
			s.completion = chunk.Usage.CompletionTokens
			s.usageSeen = true
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		content := chunk.Choices[0].Delta.Content
		if content == "" {
			// Reasoning and role-only frames are skipped on purpose.
			continue
		}
		// Guard against provider text that would inject our own stream markers.
		content = strings.ReplaceAll(content, "\x00", "")
		return content, false, nil
	}
	if err := s.scanner.Err(); err != nil {
		return "", false, fmt.Errorf("chat stream read failed: %w", err)
	}
	s.done = true
	return "", true, nil
}

func (s *chatSSEStream) Usage() (int, int) {
	if !s.usageSeen {
		return 0, 0
	}
	return s.prompt, s.completion
}

func (s *chatSSEStream) Close() error { return s.body.Close() }
