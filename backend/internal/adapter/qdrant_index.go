package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const knowledgeCollection = "campusclaw_chunks"

var ErrVectorUnavailable = repository.ErrVectorUnavailable

// QdrantIndex talks to Qdrant over its REST API. The collection is cosine and
// stores only vectors plus a non-text payload pointer.
type QdrantIndex struct {
	BaseURL   string
	Dimension int
	Client    *http.Client
}

func NewQdrantIndex(baseURL string, dimension int, client *http.Client) (*QdrantIndex, error) {
	parsed, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || dimension < 1 {
		return nil, errors.New("invalid qdrant configuration")
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	} else {
		cloned := *client
		client = &cloned
		client.Timeout = 5 * time.Second
	}
	return &QdrantIndex{BaseURL: strings.TrimRight(baseURL, "/"), Dimension: dimension, Client: client}, nil
}

func (q *QdrantIndex) Ready(ctx context.Context) error {
	if q == nil || q.Client == nil {
		return ErrVectorUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, q.BaseURL+"/readyz", nil)
	if err != nil {
		return ErrVectorUnavailable
	}
	resp, err := q.Client.Do(req)
	if err != nil {
		return ErrVectorUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ErrVectorUnavailable
	}
	return nil
}

func (q *QdrantIndex) EnsureCollection(ctx context.Context) error {
	if q == nil || q.Client == nil {
		return ErrVectorUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, q.BaseURL+"/collections/"+knowledgeCollection, nil)
	if err != nil {
		return ErrVectorUnavailable
	}
	resp, err := q.Client.Do(req)
	if err != nil {
		return ErrVectorUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	if resp.StatusCode != http.StatusNotFound {
		return ErrVectorUnavailable
	}
	body, _ := json.Marshal(map[string]any{"vectors": map[string]any{"size": q.Dimension, "distance": "Cosine"}})
	return q.do(ctx, http.MethodPut, "/collections/"+knowledgeCollection, body)
}

func (q *QdrantIndex) UpsertPoints(ctx context.Context, points []repository.VectorPoint) error {
	payload := make([]map[string]any, 0, len(points))
	for _, point := range points {
		payload = append(payload, map[string]any{
			"id":     point.ChunkID,
			"vector": point.Vector,
			"payload": map[string]any{
				"chunk_id": point.ChunkID, "document_id": point.DocumentID,
				"revision": point.Revision, "sequence": point.Sequence, "owner_scope": point.Scope,
			},
		})
	}
	body, err := json.Marshal(map[string]any{"points": payload})
	if err != nil {
		return ErrVectorUnavailable
	}
	return q.do(ctx, http.MethodPut, "/collections/"+knowledgeCollection+"/points?wait=true", body)
}

func (q *QdrantIndex) DeleteDocument(ctx context.Context, documentID string) error {
	body, _ := json.Marshal(map[string]any{"filter": map[string]any{"must": []any{
		map[string]any{"key": "document_id", "match": map[string]any{"value": documentID}},
	}}})
	return q.do(ctx, http.MethodPost, "/collections/"+knowledgeCollection+"/points/delete?wait=true", body)
}

func (q *QdrantIndex) VectorSearch(ctx context.Context, scopes []string, vector []float32, limit int, threshold float64) ([]repository.VectorHit, error) {
	if len(scopes) == 0 || len(vector) != q.Dimension || limit < 1 {
		return nil, ErrVectorUnavailable
	}
	body, err := json.Marshal(map[string]any{
		"vector": vector, "limit": limit, "score_threshold": threshold, "with_payload": true,
		"filter": map[string]any{"must": []any{
			map[string]any{"key": "owner_scope", "match": map[string]any{"any": scopes}},
		}},
	})
	if err != nil {
		return nil, ErrVectorUnavailable
	}
	data, err := q.call(ctx, http.MethodPost, "/collections/"+knowledgeCollection+"/points/search", body)
	if err != nil {
		return nil, err
	}
	var out struct {
		Result []struct {
			ID      string  `json:"id"`
			Score   float64 `json:"score"`
			Payload struct {
				ChunkID string `json:"chunk_id"`
			} `json:"payload"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, ErrVectorUnavailable
	}
	hits := make([]repository.VectorHit, 0, len(out.Result))
	for _, item := range out.Result {
		chunkID := item.Payload.ChunkID
		if chunkID == "" {
			chunkID = item.ID
		}
		hits = append(hits, repository.VectorHit{ChunkID: chunkID, Score: item.Score})
	}
	return hits, nil
}

func (q *QdrantIndex) do(ctx context.Context, method, path string, body []byte) error {
	_, err := q.call(ctx, method, path, body)
	return err
}

func (q *QdrantIndex) call(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	if q == nil || q.Client == nil {
		return nil, ErrVectorUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, method, q.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, ErrVectorUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := q.Client.Do(req)
	if err != nil {
		return nil, ErrVectorUnavailable
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, ErrVectorUnavailable
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("%w: status %d", ErrVectorUnavailable, resp.StatusCode)
	}
	return data, nil
}
