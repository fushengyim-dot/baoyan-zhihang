package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestQdrantIndexCreatesCosineCollectionAndStoresNoText(t *testing.T) {
	var created bool
	var upsert map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/readyz":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/collections/campusclaw_chunks":
			if !created {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPut && r.URL.Path == "/collections/campusclaw_chunks":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			vectors, _ := body["vectors"].(map[string]any)
			if vectors["size"] != float64(2048) || vectors["distance"] != "Cosine" {
				t.Errorf("collection contract changed: %+v", vectors)
			}
			created = true
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/collections/campusclaw_chunks/points"):
			_ = json.NewDecoder(r.Body).Decode(&upsert)
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	index, err := NewQdrantIndex(server.URL, 2048, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := index.EnsureCollection(ctx); err != nil {
		t.Fatal(err)
	}
	if err := index.EnsureCollection(ctx); err != nil {
		t.Fatal(err)
	}
	if err := index.UpsertPoints(ctx, []repository.VectorPoint{{ChunkID: "c1", DocumentID: "d1", Revision: 1, Sequence: 1, Scope: "platform", Vector: make([]float32, 2048)}}); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(upsert)
	if strings.Contains(string(raw), "正文") || strings.Contains(string(raw), "text") {
		t.Fatalf("vector payload leaked chunk text: %s", raw)
	}
	if !strings.Contains(string(raw), `"chunk_id":"c1"`) || !strings.Contains(string(raw), `"owner_scope":"platform"`) {
		t.Fatalf("payload pointer missing: %s", raw)
	}
}

func TestQdrantIndexSearchSendsScopeFilterAndThreshold(t *testing.T) {
	var search map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/collections/campusclaw_chunks/points/search" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&search)
		_, _ = io.WriteString(w, `{"result":[{"id":"c1","score":0.71,"payload":{"chunk_id":"c1"}}]}`)
	}))
	defer server.Close()
	index, err := NewQdrantIndex(server.URL, 2, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.VectorSearch(context.Background(), []string{"platform", "student-1"}, []float32{1, 0}, 4, 0.35)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].ChunkID != "c1" || hits[0].Score != 0.71 {
		t.Fatalf("unexpected hits: %+v", hits)
	}
	if search["score_threshold"] != 0.35 || search["limit"] != float64(4) {
		t.Fatalf("threshold or limit dropped: %+v", search)
	}
	filter, _ := search["filter"].(map[string]any)
	must, _ := filter["must"].([]any)
	if len(must) != 1 {
		t.Fatalf("missing scope filter: %+v", search)
	}
	raw, _ := json.Marshal(must)
	if !strings.Contains(string(raw), "owner_scope") || !strings.Contains(string(raw), "student-1") {
		t.Fatalf("scope filter not bound to the session: %s", raw)
	}
}

func TestQdrantIndexReportsDependencyFailureInsteadOfFakeScores(t *testing.T) {
	index, err := NewQdrantIndex("http://127.0.0.1:1", 2, &http.Client{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := index.VectorSearch(context.Background(), []string{"platform"}, []float32{1, 0}, 4, 0.35); !errors.Is(err, repository.ErrVectorUnavailable) {
		t.Fatalf("down index did not report unavailability: %v", err)
	}
	if err := index.Ready(context.Background()); !errors.Is(err, repository.ErrVectorUnavailable) {
		t.Fatalf("ready check did not fail: %v", err)
	}
}
