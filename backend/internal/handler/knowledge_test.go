package handler

import (
	"context"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type knowledgeReaderStub struct {
	chunks map[string]repository.KnowledgeChunk
}

func (s knowledgeReaderStub) ChunkByID(_ context.Context, _ []string, id string) (repository.KnowledgeChunk, error) {
	chunk, ok := s.chunks[id]
	if !ok {
		return repository.KnowledgeChunk{}, repository.ErrNotFound
	}
	return chunk, nil
}

type knowledgeStub struct {
	actor  string
	in     service.SearchInput
	result service.SearchResult
	err    error
	calls  int
}

func (s *knowledgeStub) Search(_ context.Context, actor string, in service.SearchInput) (service.SearchResult, error) {
	s.calls++
	s.actor, s.in = actor, in
	if s.err != nil {
		return service.SearchResult{}, s.err
	}
	switch in.Mode {
	case "", service.RetrievalModeKeyword, service.RetrievalModeVector, service.RetrievalModeHybrid:
	default:
		return service.SearchResult{}, service.ErrKnowledgeInvalid
	}
	return s.result, nil
}

func TestKnowledgeSearchRequiresSessionAndUsesServerActor(t *testing.T) {
	stub := &knowledgeStub{result: service.SearchResult{Mode: "keyword", Citations: []service.SearchCitation{{Ordinal: 1, ChunkID: "c1"}}}}
	h := WithKnowledgeSearch(http.NotFoundHandler(), service.Accounts{Store: accountRoleStub{}}, stub, knowledgeReaderStub{chunks: map[string]repository.KnowledgeChunk{"c1": {ChunkID: "c1", DocumentID: "doc-1", Title: "招生简章", Text: "计算机学院推免要求", StartChar: 10, EndChar: 20}}}, service.KnowledgeRetrieval{})
	send := func(token, body string, extra ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/knowledge/search", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: token})
		}
		for i := 0; i+1 < len(extra); i += 2 {
			r.Header.Set(extra[i], extra[i+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if got := send("", `{"query":"计算机","mode":"keyword"}`); got.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status=%d", got.Code)
	}
	if got := send("student-token", `{"query":"计算机","mode":"keyword"}`); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"ordinal":1`) {
		t.Fatalf("student status=%d body=%s", got.Code, got.Body.String())
	}
	if stub.actor != "student-1" {
		t.Fatalf("scope was not taken from the session: %q", stub.actor)
	}
	if got := send("student-token", `{"query":"计算机","mode":"keyword","actor":"student-2"}`); got.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status=%d", got.Code)
	}
	if got := send("student-token", `{"query":"计算机","mode":"semantic"}`); got.Code != http.StatusBadRequest {
		t.Fatalf("invalid mode status=%d", got.Code)
	}
	if got := send("student-token", `{"query":"计算机","mode":"keyword"}`+`{"query":"x"}`, "Origin", "https://evil.example"); got.Code != http.StatusForbidden {
		t.Fatalf("cross-origin status=%d", got.Code)
	}
	if got := send("student-token", `{"query":"计算机","mode":"keyword"}`, "Origin", "http://example.com"); !strings.Contains(got.Body.String(), "c1") {
		t.Fatalf("same-origin request rejected: %d %s", got.Code, got.Body.String())
	}
	get := func(id string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/knowledge/chunks/"+id, nil)
		r.AddCookie(&http.Cookie{Name: "n3_session", Value: "student-token"})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if got := get("c1"); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), "计算机学院推免要求") {
		t.Fatalf("chunk lookup status=%d body=%s", got.Code, got.Body.String())
	}
	if got := get("foreign"); got.Code != http.StatusNotFound {
		t.Fatalf("foreign chunk status=%d", got.Code)
	}
}

func TestKnowledgeSearchMapsVectorFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"disabled", service.ErrVectorModeDisabled, http.StatusForbidden, "VECTOR_DISABLED"},
		{"down", repository.ErrVectorUnavailable, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE"},
		{"invalid", service.ErrKnowledgeInvalid, http.StatusBadRequest, "INVALID_ARGUMENT"},
		{"unexpected", errors.New("boom"), http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := WithKnowledgeSearch(http.NotFoundHandler(), service.Accounts{Store: accountRoleStub{}}, &knowledgeStub{err: tc.err}, knowledgeReaderStub{}, service.KnowledgeRetrieval{})
			r := httptest.NewRequest(http.MethodPost, "/api/v1/knowledge/search", strings.NewReader(`{"query":"计算机","mode":"vector"}`))
			r.Header.Set("Content-Type", "application/json")
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: "student-token"})
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.code) {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
		})
	}
}
