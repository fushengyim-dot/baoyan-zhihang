package handler

import (
	"context"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// reviewListStub 只实现“列资料”这一条路径，其余方法给零值：
// 知识库页只需要清单，不该顺手把发布/审核的副作用带进单测。
type reviewListStub struct {
	items  []repository.DocumentSummary
	actor  string
	called int
}

func (s *reviewListStub) Documents(_ context.Context, actor string) ([]repository.DocumentSummary, error) {
	s.called++
	s.actor = actor
	return s.items, nil
}
func (*reviewListStub) ReadReview(context.Context, string, string) (repository.TeacherReview, error) {
	return repository.TeacherReview{}, repository.ErrTeacherUploadNotFound
}
func (*reviewListStub) CorrectReview(context.Context, string, string, repository.ReviewInput) (repository.TeacherReview, error) {
	return repository.TeacherReview{}, repository.ErrReviewConflict
}
func (*reviewListStub) SetPublication(context.Context, string, string, int64, bool) (repository.TeacherReview, error) {
	return repository.TeacherReview{}, repository.ErrReviewConflict
}
func (*reviewListStub) SearchPublished(context.Context, string) ([]repository.PublishedChunk, error) {
	return nil, nil
}

func documentsHandler(stub *reviewListStub) http.Handler {
	return WithTeacherReviews(http.NotFoundHandler(), service.Accounts{Store: accountRoleStub{}}, service.TeacherReviews{Store: stub})
}

// 知识库页只对教师开放：学生和未登录都不能把我提交的资料清单读走。
func TestTeacherDocumentsListRoleBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, token string
		want        int
	}{
		{"未登录", "", http.StatusUnauthorized},
		{"学生", "student-token", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &reviewListStub{}
			r := httptest.NewRequest(http.MethodGet, "/api/v1/teacher-information/documents", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			documentsHandler(stub).ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("期望 %d，实际 %d，响应 %s", tc.want, w.Code, w.Body.String())
			}
			if stub.called != 0 {
				t.Fatalf("被拒绝的请求不应查库，实际调用 %d 次", stub.called)
			}
		})
	}
}

// 教师看到的是自己的清单：状态、机构、块数都要带出来，正文不出现在列表里。
func TestTeacherDocumentsListReturnsSummaries(t *testing.T) {
	stub := &reviewListStub{items: []repository.DocumentSummary{{
		ID: "doc-1", Title: "升学政策汇编", FileName: "2026升学.xlsx", Format: "xlsx",
		Status: "published", Version: 3, Institution: "示例大学", OfficialURL: "https://example.edu/zc",
		Chunks: 7, Chars: 8123, SubmittedAt: "2026-12-05 19:00",
	}}}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/teacher-information/documents", nil)
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "teacher-token"})
	w := httptest.NewRecorder()
	documentsHandler(stub).ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d，响应 %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, want := range []string{`"items"`, `"doc-1"`, `"published"`, `"chunks":7`, `"chars":8123`, "升学政策汇编"} {
		if !strings.Contains(body, want) {
			t.Fatalf("响应缺少 %s：%s", want, body)
		}
	}
	if stub.actor != "teacher-1" {
		t.Fatalf("应按登录教师过滤，实际 actor=%q", stub.actor)
	}
}

// 同一个路径上的 POST 是资料上传。清单接口只接管 GET，
// 否则教师上传会被这里 405 掉，前端只能看到“服务暂不可用”。
func TestTeacherDocumentsListDoesNotSwallowUpload(t *testing.T) {
	stub := &reviewListStub{}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/teacher-information/documents", strings.NewReader(""))
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "teacher-token"})
	w := httptest.NewRecorder()
	documentsHandler(stub).ServeHTTP(w, r)
	if w.Code == http.StatusMethodNotAllowed {
		t.Fatalf("POST 上传被清单接口拦截成 405")
	}
	if stub.called != 0 {
		t.Fatalf("上传请求不应走清单查询，实际调用 %d 次", stub.called)
	}
}
