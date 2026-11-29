package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"group-platform/internal/repository"
	"group-platform/internal/service"
)

// A 批任务 2.1：学生身份不得调用资料检索接口。
// 判据：返回 403 且 code=FORBIDDEN。当前实现只校验“已登录”，未校验角色。
func TestKnowledgeSearchRejectsStudentActor(t *testing.T) {
	stub := &knowledgeStub{result: service.SearchResult{Mode: "keyword"}}
	h := WithKnowledgeSearch(http.NotFoundHandler(), service.Accounts{Store: accountRoleStub{}}, stub, knowledgeReaderStub{chunks: map[string]repository.KnowledgeChunk{}}, service.KnowledgeRetrieval{})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/knowledge/search", strings.NewReader(`{"query":"推免","mode":"keyword","top_k":3}`))
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "student-token"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("学生调用资料检索应被拒绝，实际状态码 %d，响应 %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "FORBIDDEN") {
		t.Fatalf("错误码应为 FORBIDDEN，实际响应 %s", w.Body.String())
	}
	if stub.calls != 0 {
		t.Fatalf("学生请求不应触达检索服务，实际调用 %d 次", stub.calls)
	}
}

// A 批任务 2.2：教师身份可以调用资料检索接口。
func TestKnowledgeSearchAllowsTeacherActor(t *testing.T) {
	stub := &knowledgeStub{result: service.SearchResult{Mode: "keyword"}}
	h := WithKnowledgeSearch(http.NotFoundHandler(), service.Accounts{Store: accountRoleStub{}}, stub, knowledgeReaderStub{chunks: map[string]repository.KnowledgeChunk{}}, service.KnowledgeRetrieval{})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/knowledge/search", strings.NewReader(`{"query":"推免","mode":"keyword","top_k":3}`))
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "teacher-token"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("教师调用资料检索应成功，实际状态码 %d，响应 %s", w.Code, w.Body.String())
	}
}

// A 批任务 2.3：未登录不得调用资料检索接口。
func TestKnowledgeSearchRejectsAnonymous(t *testing.T) {
	stub := &knowledgeStub{result: service.SearchResult{Mode: "keyword"}}
	h := WithKnowledgeSearch(http.NotFoundHandler(), service.Accounts{Store: accountRoleStub{}}, stub, knowledgeReaderStub{chunks: map[string]repository.KnowledgeChunk{}}, service.KnowledgeRetrieval{})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/knowledge/search", strings.NewReader(`{"query":"推免","mode":"keyword","top_k":3}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("未登录调用资料检索应返回 401，实际状态码 %d", w.Code)
	}
}
