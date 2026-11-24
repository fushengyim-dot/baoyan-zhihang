package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"group-platform/internal/repository"
)

type memoryEmbeddingBudget struct {
	mu                         sync.Mutex
	limit, committed, reserved int
	items                      map[string]int
}

func newMemoryEmbeddingBudget(limit int) *memoryEmbeddingBudget {
	return &memoryEmbeddingBudget{limit: limit, items: make(map[string]int)}
}

func (b *memoryEmbeddingBudget) ReserveEmbeddingUsage(_ context.Context, id string, tokens, limit int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if limit != b.limit || b.committed+b.reserved+tokens > b.limit {
		return repository.ErrEmbeddingBudgetExceeded
	}
	if _, exists := b.items[id]; exists {
		return repository.ErrEmbeddingReservationConflict
	}
	b.items[id] = tokens
	b.reserved += tokens
	return nil
}

func (b *memoryEmbeddingBudget) CommitEmbeddingUsage(_ context.Context, id string, actual int) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	reserved, ok := b.items[id]
	if !ok || actual < 0 || actual > reserved {
		return repository.ErrEmbeddingReservationConflict
	}
	b.reserved -= reserved
	b.committed += actual
	delete(b.items, id)
	return nil
}

func (b *memoryEmbeddingBudget) ReleaseEmbeddingUsage(_ context.Context, id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	reserved, ok := b.items[id]
	if !ok {
		return repository.ErrEmbeddingReservationConflict
	}
	b.reserved -= reserved
	delete(b.items, id)
	return nil
}

func embeddingTestConfig(baseURL string) EmbeddingGatewayConfig {
	return EmbeddingGatewayConfig{
		BaseURL: baseURL, Model: "course-embedding",
		APIKey: "synthetic-test-key", Dimension: 2,
		TimeoutSeconds: 2, MaxRetries: 1, DailyTokenBudget: 100,
		Budget: newMemoryEmbeddingBudget(100),
	}
}

func TestEmbeddingGatewayUsesServerCredentialAndValidatesVector(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/embeddings" {
			t.Errorf("unexpected request target: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer synthetic-test-key" {
			t.Error("server credential was not sent as bearer authorization")
		}
		var input embeddingRequest
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if input.Model != "course-embedding" || input.Input != "synthetic sentence" {
			t.Errorf("unexpected embedding request: %+v", input)
		}
		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.25,-0.5]}],"usage":{"prompt_tokens":7}}`))
	}))
	defer server.Close()
	c := embeddingTestConfig(server.URL + "/v1")
	g, err := NewEmbeddingGateway(c, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	vector, tokens, err := g.Embed(context.Background(), "synthetic sentence", false)
	if err != nil || tokens != 7 || len(vector) != 2 || vector[0] != .25 || vector[1] != -.5 {
		t.Fatalf("vector=%v tokens=%d err=%v", vector, tokens, err)
	}
	budget := c.Budget.(*memoryEmbeddingBudget)
	if budget.committed != 7 || budget.reserved != 0 {
		t.Fatalf("budget after success: committed=%d reserved=%d", budget.committed, budget.reserved)
	}
}

func TestEmbeddingGatewayPrivateTextGateAndDisabledConfig(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.1,0.2]}],"usage":{"prompt_tokens":1}}`))
	}))
	defer server.Close()
	g, err := NewEmbeddingGateway(embeddingTestConfig(server.URL), server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := g.Embed(context.Background(), "student query", true); err == nil || !strings.Contains(err.Error(), "private text") {
		t.Fatalf("private text was not blocked: %v", err)
	}
	if calls.Load() != 0 {
		t.Fatal("private input reached the external endpoint")
	}
	if _, err := NewEmbeddingGateway(EmbeddingGatewayConfig{}, nil); err == nil {
		t.Fatal("disabled gateway configuration was accepted")
	}
}

func TestEmbeddingGatewayRetriesTemporaryFailureAndRejectsWrongDimension(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			http.Error(w, "temporary", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.1]}],"usage":{"prompt_tokens":1}}`))
	}))
	defer server.Close()
	g, err := NewEmbeddingGateway(embeddingTestConfig(server.URL), server.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, _, err := g.Embed(ctx, "synthetic", false); err == nil || !strings.Contains(err.Error(), "shape") {
		t.Fatalf("wrong vector dimension was accepted: %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("temporary failure attempts=%d, want 2", calls.Load())
	}
	budget := g.budget.(*memoryEmbeddingBudget)
	// The ambiguous 503 keeps the reservation charged, and the successful retry
	// then bills its reported usage once.
	if want := reserveEmbeddingTokens("synthetic") + 1; budget.committed != want || budget.reserved != 0 {
		t.Fatalf("budget after ambiguous failure and response: committed=%d reserved=%d, want %d", budget.committed, budget.reserved, want)
	}
}

func TestEmbeddingGatewayBudgetRejectsBeforeHTTP(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.1,0.2]}],"usage":{"prompt_tokens":1}}`))
	}))
	defer server.Close()
	c := embeddingTestConfig(server.URL)
	c.DailyTokenBudget = 5
	c.Budget = newMemoryEmbeddingBudget(5)
	g, err := NewEmbeddingGateway(c, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = g.Embed(context.Background(), "sixsix", false)
	if !errors.Is(err, repository.ErrEmbeddingBudgetExceeded) || calls.Load() != 0 {
		t.Fatalf("budget rejection err=%v calls=%d", err, calls.Load())
	}
}

func TestEmbeddingGatewayChargesReservationWhenUsageIsMissing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.1,0.2]}]}`))
	}))
	defer server.Close()
	c := embeddingTestConfig(server.URL)
	g, err := NewEmbeddingGateway(c, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = g.Embed(context.Background(), "synthetic", false)
	if err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("missing usage was accepted: %v", err)
	}
	budget := c.Budget.(*memoryEmbeddingBudget)
	// The ambiguous 503 keeps the reservation charged, and the successful retry
	// then bills its reported usage once.
	if want := reserveEmbeddingTokens("synthetic"); budget.committed != want || budget.reserved != 0 {
		t.Fatalf("missing-usage response budget: committed=%d reserved=%d, want %d", budget.committed, budget.reserved, want)
	}
}

func TestEmbeddingGatewayAcceptsTokenCountAboveByteLength(t *testing.T) {
	// The course tokenizer emits one token per Chinese character plus overhead,
	// which is more than the UTF-8 byte length for short queries.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.1,0.2]}],"usage":{"prompt_tokens":22}}`))
	}))
	defer server.Close()
	c := embeddingTestConfig(server.URL)
	c.Dimension = 2
	c.AllowPrivateText = true
	g, err := NewEmbeddingGateway(c, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if _, tokens, err := g.Embed(context.Background(), "申诉渠道怎么走", true); err != nil || tokens != 22 {
		t.Fatalf("short chinese query rejected: tokens=%d err=%v", tokens, err)
	}
}
