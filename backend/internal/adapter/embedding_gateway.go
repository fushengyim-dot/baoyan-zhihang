package adapter

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"group-platform/internal/repository"
)

const (
	maxEmbeddingResponseBytes = 20 << 20
	embeddingReserveOverhead  = 8
)

type EmbeddingGateway struct {
	baseURL, model, apiKey string
	dimension, retries     int
	allowPrivateText       bool
	dailyTokenBudget       int
	budget                 repository.EmbeddingUsageBudget
	client                 *http.Client
}

type EmbeddingGatewayConfig struct {
	BaseURL, Model, APIKey    string
	Dimension, TimeoutSeconds int
	MaxRetries                int
	AllowPrivateText          bool
	DailyTokenBudget          int
	Budget                    repository.EmbeddingUsageBudget
}

type embeddingRequest struct {
	Model string `json:"model"`
	Input string `json:"input"`
}

type embeddingResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
	Usage struct {
		PromptTokens *int `json:"prompt_tokens"`
	} `json:"usage"`
}

func NewEmbeddingGateway(c EmbeddingGatewayConfig, client *http.Client) (*EmbeddingGateway, error) {
	if c.BaseURL == "" || c.Model == "" || c.APIKey == "" || c.Dimension < 1 || c.TimeoutSeconds < 1 || c.MaxRetries < 0 || c.DailyTokenBudget < 1 || c.Budget == nil {
		return nil, errors.New("embedding gateway is not configured")
	}
	if client == nil {
		client = &http.Client{}
	} else {
		cloned := *client
		client = &cloned
	}
	client.Timeout = time.Duration(c.TimeoutSeconds) * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &EmbeddingGateway{
		baseURL: strings.TrimRight(c.BaseURL, "/"), model: c.Model,
		apiKey: c.APIKey, dimension: c.Dimension,
		retries: c.MaxRetries, allowPrivateText: c.AllowPrivateText,
		client: client, budget: c.Budget, dailyTokenBudget: c.DailyTokenBudget,
	}, nil
}

func (g *EmbeddingGateway) Embed(ctx context.Context, input string, private bool) ([]float32, int, error) {
	if g == nil || g.client == nil || g.budget == nil || g.dailyTokenBudget < 1 {
		return nil, 0, errors.New("embedding gateway is unavailable")
	}
	if private && !g.allowPrivateText {
		return nil, 0, errors.New("private text is not enabled for external embedding")
	}
	if strings.TrimSpace(input) == "" || !utf8.ValidString(input) || len(input) > maxEmbeddingResponseBytes {
		return nil, 0, errors.New("invalid embedding input")
	}
	body, err := json.Marshal(embeddingRequest{Model: g.model, Input: input})
	if err != nil {
		return nil, 0, errors.New("could not prepare embedding request")
	}
	// Reserve before the call so a runaway client cannot overspend the daily
	// budget. The unit is tokens, and the course tokenizer emits slightly more
	// tokens than UTF-8 bytes for very short Chinese queries (one token per
	// character plus a small prompt overhead), so a pure byte count is not a
	// safe upper bound. Two tokens per rune plus the request overhead covers
	// both Chinese and latin input without inflating the ledger.
	reservedTokens := reserveEmbeddingTokens(input)
	if reservedTokens > g.dailyTokenBudget {
		return nil, 0, repository.ErrEmbeddingBudgetExceeded
	}
	for attempt := 0; attempt <= g.retries; attempt++ {
		reservationID, idErr := embeddingReservationID()
		if idErr != nil {
			return nil, 0, errors.New("embedding request unavailable")
		}
		if err := g.budget.ReserveEmbeddingUsage(ctx, reservationID, reservedTokens, g.dailyTokenBudget); err != nil {
			return nil, 0, err
		}
		response, retry, charged, callErr := g.call(ctx, body)
		if callErr != nil {
			if charged {
				if err := g.budget.CommitEmbeddingUsage(ctx, reservationID, reservedTokens); err != nil {
					return nil, 0, errors.New("embedding usage reconciliation failed")
				}
			} else if err := g.budget.ReleaseEmbeddingUsage(ctx, reservationID); err != nil {
				return nil, 0, errors.New("embedding usage release failed")
			}
			if !retry || attempt == g.retries {
				return nil, 0, callErr
			}
			wait := time.Duration(50*(1<<attempt)) * time.Millisecond
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, 0, errors.New("embedding request canceled")
			case <-timer.C:
			}
			continue
		}
		if response.Usage.PromptTokens == nil || *response.Usage.PromptTokens < 0 || *response.Usage.PromptTokens > reservedTokens {
			if err := g.budget.CommitEmbeddingUsage(ctx, reservationID, reservedTokens); err != nil {
				return nil, 0, errors.New("embedding usage reconciliation failed")
			}
			return nil, 0, errors.New("embedding response usage is invalid")
		}
		if err := g.budget.CommitEmbeddingUsage(ctx, reservationID, *response.Usage.PromptTokens); err != nil {
			return nil, 0, errors.New("embedding usage reconciliation failed")
		}
		if len(response.Data) != 1 || len(response.Data[0].Embedding) != g.dimension {
			return nil, 0, errors.New("embedding response shape is invalid")
		}
		vector := make([]float32, len(response.Data[0].Embedding))
		for i, value := range response.Data[0].Embedding {
			if math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value) > math.MaxFloat32 {
				return nil, 0, errors.New("embedding response contains an invalid vector value")
			}
			vector[i] = float32(value)
		}
		return vector, *response.Usage.PromptTokens, nil
	}
	return nil, 0, errors.New("embedding gateway request failed")
}

// reserveEmbeddingTokens upper-bounds the tokens a single request can bill so
// the reservation can never be smaller than the reported usage.
func reserveEmbeddingTokens(input string) int {
	reserved := 2*utf8.RuneCountInString(input) + embeddingReserveOverhead
	if raw := len(input) + embeddingReserveOverhead; raw > reserved {
		reserved = raw
	}
	return reserved
}

func embeddingReservationID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(raw[:])
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}

func (g *EmbeddingGateway) call(ctx context.Context, body []byte) (embeddingResponse, bool, bool, error) {
	var result embeddingResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return result, false, false, errors.New("invalid embedding gateway request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	resp, err := g.client.Do(req)
	if err != nil {
		return result, true, true, errors.New("embedding gateway request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxEmbeddingResponseBytes))
		return result, true, false, errors.New("embedding gateway temporarily unavailable")
	}
	if resp.StatusCode >= 500 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxEmbeddingResponseBytes))
		return result, true, true, errors.New("embedding gateway temporarily unavailable")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxEmbeddingResponseBytes))
		return result, false, false, fmt.Errorf("embedding gateway returned status %d", resp.StatusCode)
	}
	limited := io.LimitReader(resp.Body, maxEmbeddingResponseBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil || len(data) > maxEmbeddingResponseBytes {
		return result, false, true, errors.New("embedding gateway response is unavailable or too large")
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, false, true, errors.New("embedding gateway response is invalid")
	}
	return result, false, true, nil
}
