package handler

import (
	"context"
	"encoding/json"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type catalogHandlerStub struct {
	created int
	public  []repository.CatalogRecord
	teacher []repository.CatalogRecord
}

func (s *catalogHandlerStub) Create(_ context.Context, actor, key string, in repository.CatalogInput) (repository.CatalogRecord, error) {
	s.created++
	return repository.CatalogRecord{ID: "00000000-0000-4000-8000-000000000001", Kind: in.Kind, Institution: in.Institution, Name: in.Name, Status: "draft", Version: 1}, nil
}
func (s *catalogHandlerStub) Update(context.Context, string, string, int, repository.CatalogInput) (repository.CatalogRecord, error) {
	return repository.CatalogRecord{}, nil
}
func (s *catalogHandlerStub) Publish(context.Context, string, string, int, bool) (repository.CatalogRecord, error) {
	return repository.CatalogRecord{}, nil
}
func (s *catalogHandlerStub) TeacherList(context.Context) ([]repository.CatalogRecord, error) {
	return s.teacher, nil
}
func (s *catalogHandlerStub) PublicList(context.Context) ([]repository.CatalogRecord, error) {
	return s.public, nil
}

func TestTeacherCatalogAuthorizationInputAndPublicProjection(t *testing.T) {
	store := &catalogHandlerStub{public: []repository.CatalogRecord{{ID: "public", Kind: "program", Institution: "示例大学", Name: "计算机", Status: "published", SourceType: "official", SourceURL: "https://example.edu"}}}
	accounts := service.Accounts{Store: accountRoleStub{}}
	h := WithTeacherCatalog(http.NotFoundHandler(), accounts, store)
	send := func(method, path, token, body, key, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: token})
		}
		if key != "" {
			r.Header.Set("Idempotency-Key", key)
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, tc := range []struct {
		token string
		want  int
	}{{"", 401}, {"student-token", 403}} {
		w := send(http.MethodPost, "/api/v1/teacher/catalog", tc.token, `{}`, "key", "")
		if w.Code != tc.want {
			t.Fatalf("write status=%d want=%d", w.Code, tc.want)
		}
	}
	if store.created != 0 {
		t.Fatal("unauthorized request reached catalog store")
	}
	body := `{"kind":"mentor","institution":"示例大学","name":"导师甲","summary":"研究方向","source_type":"official","source_title":"院系网页","source_url":"https://example.edu/a"}`
	if w := send(http.MethodPost, "/api/v1/teacher/catalog", "teacher-token", body, "key", "https://evil.invalid"); w.Code != 403 {
		t.Fatalf("cross-origin status=%d", w.Code)
	}
	if store.created != 0 {
		t.Fatal("cross-origin write reached catalog store")
	}
	if w := send(http.MethodPost, "/api/v1/teacher/catalog", "teacher-token", body, "key", ""); w.Code != 201 {
		t.Fatalf("teacher create status=%d body=%s", w.Code, w.Body.String())
	}
	if store.created != 1 {
		t.Fatalf("create count=%d", store.created)
	}
	if w := send(http.MethodPost, "/api/v1/teacher/catalog", "teacher-token", strings.TrimSuffix(body, "}")+`,"unexpected":true}`, "key2", ""); w.Code != 400 {
		t.Fatalf("unknown field status=%d", w.Code)
	}
	public := send(http.MethodGet, "/api/v1/public-catalog", "", "", "", "")
	if public.Code != 200 || !strings.Contains(public.Body.String(), "published") || strings.Contains(public.Body.String(), "draft") {
		t.Fatalf("public projection=%d %s", public.Code, public.Body.String())
	}
	var envelope map[string]any
	if json.Unmarshal(public.Body.Bytes(), &envelope) != nil {
		t.Fatal("invalid JSON response")
	}
}
