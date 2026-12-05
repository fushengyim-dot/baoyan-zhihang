package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"group-platform/internal/service"
)

func TestVolunteerSimulationRouteRoleAndPrerequisites(t *testing.T) {
	store := &fakeN3{sessions: map[string]string{"student-token": "n3-student-1", "teacher-token": "n3-teacher-1"}}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	for _, tc := range []struct {
		name, token string
		want        int
	}{{"student", "student-token", 200}, {"teacher", "teacher-token", 403}, {"anonymous", "", 401}} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/student-volunteer-system/me", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
			if tc.want == 200 && !strings.Contains(w.Body.String(), `"schema_version":2`) {
				t.Fatalf("default document missing: %s", w.Body.String())
			}
		})
	}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/student-volunteer-system/me", strings.NewReader(`{"action":"submit_choice","choice":{"province":"北京市","institution":"北京大学","level":"硕士","college":"计算机学院","program":"计算机技术","study_mode":"全日制"}}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", "premature-submit")
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "student-token"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "prerequisites_incomplete") {
		t.Fatalf("premature submit: %d %s", w.Code, w.Body.String())
	}
}
