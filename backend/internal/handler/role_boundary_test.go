package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"group-platform/internal/repository"
	"group-platform/internal/service"
)

// 学生身份可以调用资料检索接口：第 4 课要求学生在本人可见范围内检索并回溯原文，
// 可见范围由检索服务的 actor scope 决定，而不是靠接口一刀切拒绝。
func TestKnowledgeSearchAllowsStudentActor(t *testing.T) {
	stub := &knowledgeStub{result: service.SearchResult{Mode: "keyword"}}
	h := WithKnowledgeSearch(http.NotFoundHandler(), service.Accounts{Store: accountRoleStub{}}, stub, knowledgeReaderStub{chunks: map[string]repository.KnowledgeChunk{}}, service.KnowledgeRetrieval{})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/knowledge/search", strings.NewReader(`{"query":"升学","mode":"keyword","top_k":3}`))
	r.Header.Set("Content-Type", "application/json")
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "student-token"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("学生检索应成功，实际状态码 %d，响应 %s", w.Code, w.Body.String())
	}
	if stub.calls != 1 {
		t.Fatalf("学生检索应触达检索服务一次，实际调用 %d 次", stub.calls)
	}
}

// A 批任务 2.2：教师身份可以调用资料检索接口。
func TestKnowledgeSearchAllowsTeacherActor(t *testing.T) {
	stub := &knowledgeStub{result: service.SearchResult{Mode: "keyword"}}
	h := WithKnowledgeSearch(http.NotFoundHandler(), service.Accounts{Store: accountRoleStub{}}, stub, knowledgeReaderStub{chunks: map[string]repository.KnowledgeChunk{}}, service.KnowledgeRetrieval{})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/knowledge/search", strings.NewReader(`{"query":"升学","mode":"keyword","top_k":3}`))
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
	r := httptest.NewRequest(http.MethodPost, "/api/v1/knowledge/search", strings.NewReader(`{"query":"升学","mode":"keyword","top_k":3}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("未登录调用资料检索应返回 401，实际状态码 %d", w.Code)
	}
}
