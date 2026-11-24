package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"group-platform/internal/service"
)

func TestTeacherOriginalAuthorization(t *testing.T) {
	for _, tc := range []struct {
		name, token string
		want        int
		wantActor   string
	}{
		{"anonymous", "", http.StatusUnauthorized, ""},
		{"student", "student-token", http.StatusForbidden, ""},
		{"teacher", "teacher-token", http.StatusNoContent, "teacher-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				actor, ok := teacherOriginalActor(r.Context())
				if !ok || actor != tc.wantActor {
					t.Error("wrong authenticated actor")
				}
				w.WriteHeader(http.StatusNoContent)
			})
			h := WithTeacherOriginalAuthorization(next, service.Accounts{Store: accountRoleStub{}})
			r := httptest.NewRequest(http.MethodPost, "/api/v1/teacher-information/documents", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want || called != (tc.wantActor != "") {
				t.Fatalf("status %d, called %v", w.Code, called)
			}
		})
	}
	h := WithTeacherOriginalAuthorization(http.NotFoundHandler(), service.Accounts{Store: accountResolverStub{err: errors.New("database down")}})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/teacher-information/documents", nil)
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "synthetic-token"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("database failure status %d", w.Code)
	}
}
