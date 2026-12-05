package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"group-platform/internal/repository"
	"group-platform/internal/service"
)

type auditFakeStore struct {
	repository.N3Store
	sessions map[string]string
	events   []repository.AuditEvent
}

func (f *auditFakeStore) ResolveSession(_ context.Context, token string) (string, string, error) {
	if role, ok := f.sessions[token]; ok {
		return "actor-" + token, role, nil
	}
	return "", "", repository.ErrNotFound
}

func (f *auditFakeStore) RecordAudit(context.Context, repository.AuditEvent) error { return nil }

func (f *auditFakeStore) TeacherAuditEvents(_ context.Context, filter repository.AuditFilter, limit int) ([]repository.AuditEvent, error) {
	if filter.Result == "unknown" {
		return nil, repository.ErrNotFound
	}
	return f.events, nil
}

func auditRequest(h http.Handler, token, query string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/audit-events"+query, nil)
	if token != "" {
		r.AddCookie(&http.Cookie{Name: "n3_session", Value: token})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestTeacherAuditEventsRoleBoundary(t *testing.T) {
	store := &auditFakeStore{
		sessions: map[string]string{"teacher-one": "teacher", "student-one": "student"},
		events: []repository.AuditEvent{{
			ID: "evt-1", RequestID: "req-1", Actor: "actor-teacher-one", ActorRole: "teacher",
			Action: "get", Target: "/api/v1/teacher/{id}", Result: "success", Status: 200,
			CreatedAt: time.Date(2026, 12, 5, 3, 0, 0, 0, time.UTC),
		}},
	}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})

	if w := auditRequest(h, "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", w.Code)
	}
	if w := auditRequest(h, "student-one", ""); w.Code != http.StatusForbidden {
		t.Fatalf("student status = %d, want 403", w.Code)
	}
	w := auditRequest(h, "teacher-one", "")
	if w.Code != http.StatusOK {
		t.Fatalf("teacher status = %d, want 200: %s", w.Code, w.Body.String())
	}
	var body struct {
		Data struct {
			Events []struct {
				Actor  string `json:"actor"`
				Target string `json:"target"`
				Result string `json:"result"`
			} `json:"events"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Data.Events) != 1 || body.Data.Events[0].Target != "/api/v1/teacher/{id}" {
		t.Fatalf("unexpected payload: %s", w.Body.String())
	}
	lowered := strings.ToLower(w.Body.String())
	for _, forbidden := range []string{"password", "session_token", "n3_session"} {
		if strings.Contains(lowered, forbidden) {
			t.Fatalf("audit payload leaked %q: %s", forbidden, w.Body.String())
		}
	}
}

func TestTeacherAuditEventsRejectsBadLimitAndUnknownResult(t *testing.T) {
	store := &auditFakeStore{sessions: map[string]string{"teacher-one": "teacher"}}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	if w := auditRequest(h, "teacher-one", "?limit=5&actor=demo01&result=denied&target=teacher"); w.Code != http.StatusOK {
		t.Fatalf("filtered query status = %d, want 200: %s", w.Code, w.Body.String())
	}
	if w := auditRequest(h, "teacher-one", "?limit=abc"); w.Code != http.StatusBadRequest {
		t.Fatalf("bad limit status = %d, want 400", w.Code)
	}
	if w := auditRequest(h, "teacher-one", "?result=unknown"); w.Code != http.StatusBadRequest {
		t.Fatalf("bad result status = %d, want 400", w.Code)
	}
}
