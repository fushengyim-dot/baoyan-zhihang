package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"group-platform/internal/service"
)

func TestTeacherVolunteerOverviewRoleBoundary(t *testing.T) {
	store := &fakeN3{sessions: map[string]string{"student": "n3-student-1", "teacher": "n3-teacher-1"}}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	for _, tc := range []struct {
		name  string
		token string
		want  int
	}{{"student", "student", http.StatusForbidden}, {"teacher", "teacher", http.StatusOK}, {"anonymous", "", http.StatusUnauthorized}} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/volunteer-overview", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
			if tc.want != http.StatusOK {
				if strings.Contains(w.Body.String(), "北京大学") || strings.Contains(w.Body.String(), "demo01") {
					t.Fatal("student data leaked to a non-teacher caller")
				}
				return
			}
			var body struct {
				Data service.TeacherVolunteerOverview `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Data.Summary.Students != 1 || body.Data.Summary.AcceptedAdmissions != 1 || body.Data.Summary.PendingNotices != 1 {
				t.Fatalf("unexpected summary: %+v", body.Data.Summary)
			}
			if body.Data.Students[0].Username != "demo01" || body.Data.Students[0].Document != nil {
				t.Fatalf("overview should carry the login name but not the full document: %+v", body.Data.Students[0])
			}
			for _, forbidden := range []string{"password", "idempotency"} {
				if strings.Contains(strings.ToLower(w.Body.String()), forbidden) {
					t.Fatalf("overview leaked %q", forbidden)
				}
			}
		})
	}
}

func TestTeacherVolunteerDetailBoundaries(t *testing.T) {
	store := &fakeN3{sessions: map[string]string{"student": "n3-student-1", "teacher": "n3-teacher-1"}}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	cases := []struct {
		name   string
		token  string
		target string
		want   int
	}{
		{"teacher reads a known student", "teacher", "/api/v1/teacher/volunteer-overview/n3-student-1", http.StatusOK},
		{"student is forbidden", "student", "/api/v1/teacher/volunteer-overview/n3-student-1", http.StatusForbidden},
		{"anonymous is rejected", "", "/api/v1/teacher/volunteer-overview/n3-student-1", http.StatusUnauthorized},
		{"unknown student", "teacher", "/api/v1/teacher/volunteer-overview/n3-student-9", http.StatusNotFound},
		{"invalid id", "teacher", "/api/v1/teacher/volunteer-overview/..%2Fsecret", http.StatusBadRequest},
		{"write is not allowed", "teacher", "/api/v1/teacher/volunteer-overview/n3-student-1?x=1", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tc.target, nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
			if tc.want == http.StatusOK && !strings.Contains(w.Body.String(), "计算机学院") {
				t.Fatalf("detail missing the choice rows: %s", w.Body.String())
			}
		})
	}
}
