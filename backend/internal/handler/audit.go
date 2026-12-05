package handler

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"group-platform/internal/repository"
)

// WithAudit writes one structured audit line per API request with the seven
// fields required by the course: actor, time, action, target, result, skill and
// usage/duration. It never changes the response; a failed lookup only means the
// actor stays empty and is marked as anonymous.
func WithAudit(next http.Handler, accounts interface {
	Actor(context.Context, string) (string, string, error)
}, logger *slog.Logger, recorder repository.AuditStore) http.Handler {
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
		actor, actorRole := "anonymous", ""
		if token := BearerToken(r); token != "" {
			if id, role, err := accounts.Actor(r.Context(), token); err == nil {
				actor, actorRole = id, role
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
		event := repository.AuditEvent{
			RequestID: w.Header().Get("X-Request-ID"),
			Actor:     actor,
			ActorRole: actorRole,
			Action:    strings.ToLower(r.Method),
			Target:    routeTemplate(r.URL.Path),
			Result:    result,
			Status:    status.status,
			Skill:     w.Header().Get("X-Audit-Skill"),
			Tokens:    w.Header().Get("X-Audit-Tokens"),
			DurationMS: time.Since(started).Milliseconds(),
		}
		if recorder != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			if err := recorder.RecordAudit(ctx, event); err != nil {
				logger.Warn("audit persist failed", "module", "audit", "request_id", event.RequestID)
			}
			cancel()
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
		if !auditIdentifierSegment.MatchString(segment) {
			continue
		}
		segments[i] = "{id}"
	}
	return strings.Join(segments, "/")
}

// auditIdentifierSegment matches opaque account or object identifiers only.
// Route names such as "volunteer-overview" or "audit-events" contain a hyphen
// and must stay readable in the audit trail.
var auditIdentifierSegment = regexp.MustCompile(`^([0-9a-f]{16,}|acct-[A-Za-z0-9]+|[A-Za-z0-9]{20,})$`)
