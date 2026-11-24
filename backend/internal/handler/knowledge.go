package handler

import (
	"context"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"io"
	"net/http"
	"strings"
	"time"
)

type knowledgeSearcher interface {
	Search(context.Context, string, service.SearchInput) (service.SearchResult, error)
}

// knowledgeChunkReader resolves one citation back to its stored原文.
type knowledgeChunkReader interface {
	ChunkByID(context.Context, []string, string) (repository.KnowledgeChunk, error)
}

// WithKnowledgeSearch exposes the lesson-4 retrieval endpoint. The owner scope
// always comes from the authenticated session, never from the request body.
func WithKnowledgeSearch(next http.Handler, accounts service.Accounts, searcher knowledgeSearcher, reader knowledgeChunkReader, scoper interface {
	Scopes(context.Context, string) []string
}) http.Handler {
	const path = "/api/v1/knowledge/search"
	const chunkPrefix = "/api/v1/knowledge/chunks/"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, chunkPrefix) {
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", http.MethodGet)
				n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
				return
			}
			actor, _, err := accounts.Actor(r.Context(), accountCookie(r))
			if err != nil {
				if errors.Is(err, repository.ErrAccountNotFound) {
					n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
				} else {
					n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				}
				return
			}
			chunkID := strings.TrimPrefix(r.URL.Path, chunkPrefix)
			if actor == "" || chunkID == "" || len(chunkID) > 64 {
				n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
				return
			}
			chunk, err := reader.ChunkByID(r.Context(), scoper.Scopes(r.Context(), actor), chunkID)
			if errors.Is(err, repository.ErrNotFound) {
				n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
				return
			}
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			n3JSON(w, http.StatusOK, "OK", chunk)
			return
		}
		if r.URL.Path != path {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
			return
		}
		if r.URL.RawQuery != "" {
			n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
			return
		}
		if !teacherUploadSameOrigin(r) {
			n3JSON(w, http.StatusForbidden, "FORBIDDEN", nil)
			return
		}
		actor, _, err := accounts.Actor(r.Context(), accountCookie(r))
		if err != nil {
			if errors.Is(err, repository.ErrAccountNotFound) {
				n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			} else {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
			}
			return
		}
		if actor == "" {
			n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			return
		}
		var in struct {
			Query string `json:"query"`
			Mode  string `json:"mode"`
			TopK  int    `json:"top_k"`
		}
		if !knowledgeDecode(w, r, &in) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		result, err := searcher.Search(ctx, actor, service.SearchInput{Query: in.Query, Mode: in.Mode, TopK: in.TopK})
		switch {
		case err == nil:
			w.Header().Set("Cache-Control", "no-store")
			n3JSON(w, http.StatusOK, "OK", result)
		case errors.Is(err, service.ErrKnowledgeInvalid):
			n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
		case errors.Is(err, service.ErrVectorModeDisabled):
			n3JSON(w, http.StatusForbidden, "VECTOR_DISABLED", nil)
		case errors.Is(err, repository.ErrVectorUnavailable):
			n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
		default:
			n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
		}
	})
}

func knowledgeDecode(w http.ResponseWriter, r *http.Request, target any) bool {
	if r.Header.Get("Content-Type") != "application/json" {
		n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
		return false
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 8<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
		return false
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
		return false
	}
	return true
}
