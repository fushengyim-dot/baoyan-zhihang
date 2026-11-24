package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// WithAudit writes one structured audit line per API request with the seven
// fields required by the course: actor, time, action, target, result, skill and
// usage/duration. It never changes the response; a failed lookup only means the
// actor stays empty and is marked as anonymous.
func WithAudit(next http.Handler, accounts interface {
	Actor(context.Context, string) (string, string, error)
}, logger *slog.Logger) http.Handler {
	if logger == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/") {
			next.ServeHTTP(w, r)
			return
		}
		started := time.Now()
		status := &n3StatusWriter{ResponseWriter: w}
		actor := "anonymous"
		if token := BearerToken(r); token != "" {
			if id, _, err := accounts.Actor(r.Context(), token); err == nil {
				actor = id
			}
		}
		next.ServeHTTP(status, r)
		result := "success"
		switch {
		case status.status == http.StatusUnauthorized || status.status == http.StatusForbidden:
			result = "denied"
		case status.status >= 500:
			result = "failed"
		case status.status >= 400:
			result = "rejected"
		}
		logger.Info("audit",
			"module", "audit",
			"request_id", w.Header().Get("X-Request-ID"),
			"actor", actor,
			"action", strings.ToLower(r.Method),
			"target", routeTemplate(r.URL.Path),
			"result", result,
			"skill", w.Header().Get("X-Audit-Skill"),
			"tokens", w.Header().Get("X-Audit-Tokens"),
			"status", status.status,
			"duration_ms", time.Since(started).Milliseconds(),
		)
	})
}

// routeTemplate replaces identifier segments with {id} so audit lines stay
// aggregatable and never carry account or session identifiers.
func routeTemplate(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		if len(segment) >= 16 || strings.HasPrefix(segment, "acct-") || strings.Contains(segment, "-") && len(segment) > 12 {
			segments[i] = "{id}"
		}
	}
	return strings.Join(segments, "/")
}
