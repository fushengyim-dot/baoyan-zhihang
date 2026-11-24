package handler

import (
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// WithMCP mounts the lesson-6 tool-service management APIs.
func WithMCP(next http.Handler, accounts chatAccounts, registry service.MCPRegistry, loggers ...*slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/teacher/mcp/") {
			next.ServeHTTP(w, r)
			return
		}
		started := time.Now()
		status := &n3StatusWriter{ResponseWriter: w}
		w = status
		defer func() {
			if len(loggers) > 0 && loggers[0] != nil {
				loggers[0].Info("request", "module", "http", "request_id", w.Header().Get("X-Request-ID"), "method", r.Method, "route", "mcp", "status", status.status, "duration_ms", time.Since(started).Milliseconds())
			}
		}()
		if r.URL.RawQuery != "" {
			n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
			return
		}
		token := BearerToken(r)
		if token == "" {
			n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			return
		}
		actor, role, err := accounts.Actor(r.Context(), token)
		if err != nil {
			n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			return
		}
		if role != "teacher" {
			n3JSON(w, http.StatusForbidden, "FORBIDDEN", nil)
			return
		}
		handleMCPRoute(w, r, actor, registry)
	})
}

func handleMCPRoute(w http.ResponseWriter, r *http.Request, actor string, registry service.MCPRegistry) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/teacher/mcp/")
	parts := strings.Split(path, "/")
	switch {
	case path == "servers":
		switch r.Method {
		case http.MethodGet:
			servers, err := registry.Store.ServersByTeacher(r.Context(), actor)
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			if servers == nil {
				servers = []repository.MCPServer{}
			}
			n3JSON(w, http.StatusOK, "OK", map[string]any{"items": servers})
		case http.MethodPost:
			var in struct {
				Name    string `json:"name"`
				BaseURL string `json:"base_url"`
			}
			if !n3Decode(w, r, &in) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			server, err := registry.Register(r.Context(), actor, in.Name, in.BaseURL, registry.Token)
			if errors.Is(err, service.ErrMCPInvalidInput) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			n3JSON(w, http.StatusCreated, "OK", server)
		default:
			w.Header().Set("Allow", "GET, POST")
			n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
		}
	case len(parts) == 2 && parts[0] == "servers" && r.Method == http.MethodDelete:
		if err := registry.Store.DeleteServer(r.Context(), actor, parts[1]); err != nil {
			n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
			return
		}
		n3JSON(w, http.StatusOK, "OK", map[string]bool{"deleted": true})
	case len(parts) == 3 && parts[0] == "servers" && parts[2] == "connect" && r.Method == http.MethodPost:
		server, err := registry.Connect(r.Context(), actor, parts[1])
		if errors.Is(err, repository.ErrMCPServerNotFound) {
			n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
			return
		}
		if err != nil {
			n3JSON(w, http.StatusBadGateway, "DEPENDENCY_UNAVAILABLE", map[string]string{"reason": err.Error()})
			return
		}
		n3JSON(w, http.StatusOK, "OK", server)
	case len(parts) == 3 && parts[0] == "servers" && parts[2] == "disconnect" && r.Method == http.MethodPost:
		server, err := registry.Disconnect(r.Context(), actor, parts[1])
		if errors.Is(err, repository.ErrMCPServerNotFound) {
			n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
			return
		}
		if err != nil {
			n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
			return
		}
		n3JSON(w, http.StatusOK, "OK", server)
	case path == "calls" && r.Method == http.MethodGet:
		calls, err := registry.Store.ToolCallsByTeacher(r.Context(), actor, 50)
		if err != nil {
			n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
			return
		}
		if calls == nil {
			calls = []repository.MCPToolCall{}
		}
		n3JSON(w, http.StatusOK, "OK", map[string]any{"items": calls})
	default:
		n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
	}
}
