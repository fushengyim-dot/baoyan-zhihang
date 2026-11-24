package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type asyncHTTPStore struct {
	saveErr error
	repository.ExtractionSubmissionStore
	doc      repository.TeacherOriginalReference
	files    map[string][]byte
	state    string
	attempts int
	failure  string
	calls    int
}

func (m *asyncHTTPStore) ActiveTeacher(context.Context, string) (bool, error) { return true, nil }
func (m *asyncHTTPStore) Stage(_ context.Context, id string, b []byte) error {
	m.files[id] = append([]byte(nil), b...)
	return nil
}
func (m *asyncHTTPStore) Read(_ context.Context, id string, _ int64) ([]byte, error) {
	return m.files[id], nil
}
func (m *asyncHTTPStore) FindTask(_ context.Context, actor, key string) (repository.ExtractionTask, bool, error) {
	return repository.ExtractionTask{Document: m.doc, State: m.state}, m.doc.ID != "" && m.doc.TeacherID == actor && m.doc.IdempotencyKey == key, nil
}
func (m *asyncHTTPStore) Enqueue(_ context.Context, d repository.TeacherOriginalReference) (string, error) {
	if m.saveErr != nil {
		return "", m.saveErr
	}
	m.doc = d
	m.state = "pending"
	m.calls++
	return d.ID, nil
}
func (m *asyncHTTPStore) Task(_ context.Context, actor, id string) (repository.ExtractionTask, error) {
	if m.doc.ID != id || m.doc.TeacherID != actor {
		return repository.ExtractionTask{}, repository.ErrTeacherUploadNotFound
	}
	return repository.ExtractionTask{Document: m.doc, State: m.state, Attempts: m.attempts, FailureCode: m.failure}, nil
}

type asyncAccounts struct{ accountRoleStub }

func (a asyncAccounts) ResolveAccountSession(c context.Context, token string) (string, string, error) {
	if token == "other-teacher" {
		return "teacher-2", "teacher", nil
	}
	return a.accountRoleStub.ResolveAccountSession(c, token)
}
func TestTeacherAsyncHTTPAcceptanceAndPrivacy(t *testing.T) {
	m := &asyncHTTPStore{files: map[string][]byte{}}
	upload := service.TeacherAsyncUpload{Files: m, Originals: m, Store: m}
	accounts := service.Accounts{Store: asyncAccounts{}}
	h := WithTeacherAsyncUpload(http.NotFoundHandler(), true, accounts, upload)
	send := func(method, path, token, origin string, extra bool) *httptest.ResponseRecorder {
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		mw.WriteField("title", "Synthetic")
		if extra {
			mw.WriteField("actor", "teacher-2")
		}
		f, _ := mw.CreateFormFile("file", "test.pdf")
		f.Write([]byte("%PDF-1.7 synthetic fixture"))
		mw.Close()
		r := httptest.NewRequest(method, path, &b)
		r.Header.Set("Content-Type", mw.FormDataContentType())
		r.Header.Set("Idempotency-Key", "test-key")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: token})
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const base = "/api/v1/teacher-information/extraction-tasks"
	for _, tc := range []struct {
		token, origin string
		extra         bool
		want          int
	}{{"", "", false, 401}, {"student-token", "", false, 403}, {"teacher-token", "https://evil.invalid", false, 403}, {"teacher-token", "", true, 400}} {
		w := send("POST", base, tc.token, tc.origin, tc.extra)
		if w.Code != tc.want || m.calls != 0 {
			t.Fatalf("status=%d calls=%d", w.Code, m.calls)
		}
	}
	w := send("POST", base, "teacher-token", "", false)
	if w.Code != 202 || w.Header().Get("Location") != base+"/"+m.doc.ID || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("acceptance %d %s", w.Code, w.Body.String())
	}
	var out struct {
		Code string         `json:"code"`
		Data map[string]any `json:"data"`
	}
	if json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Code != "ACCEPTED" || out.Data["status"] != "pending" {
		t.Fatal("bad envelope")
	}
	w = send("POST", base, "teacher-token", "", false)
	if w.Code != 202 || m.calls != 1 || len(m.files) != 1 {
		t.Fatal("replay duplicated work")
	}
	for _, tc := range []struct {
		method, path, token string
		want                int
	}{{"GET", base + "/" + m.doc.ID, "teacher-token", 200}, {"GET", base + "/" + m.doc.ID, "other-teacher", 404}, {"GET", base + "/00000000-0000-4000-8000-000000000000", "teacher-token", 404}, {"GET", base + "/" + m.doc.ID + "?secret=x", "teacher-token", 400}, {"DELETE", base + "/" + m.doc.ID, "teacher-token", 405}, {"GET", base + "/" + m.doc.ID + "/extra", "teacher-token", 404}, {"GET", base, "teacher-token", 405}} {
		w = send(tc.method, tc.path, tc.token, "", false)
		if w.Code != tc.want {
			t.Fatalf("%s status=%d want=%d", tc.path, w.Code, tc.want)
		}
	}
	m.state = "failed"
	m.failure = "private path and token"
	w = send("GET", base+"/"+m.doc.ID, "teacher-token", "", false)
	if w.Code != 200 || strings.Contains(w.Body.String(), "private") || strings.Contains(w.Body.String(), "teacher-1") || strings.Contains(w.Body.String(), "test.pdf") {
		t.Fatal("private metadata exposed")
	}
	off := WithTeacherAsyncUpload(http.NotFoundHandler(), false, accounts, upload)
	w = httptest.NewRecorder()
	off.ServeHTTP(w, httptest.NewRequest("POST", base, nil))
	if w.Code != 404 {
		t.Fatal("disabled route active")
	}
}

func TestTeacherAsyncHTTPUnavailableRetainsOriginal(t *testing.T) {
	m := &asyncHTTPStore{files: map[string][]byte{}, saveErr: errors.New("private DB path and password")}
	h := WithTeacherAsyncUpload(http.NotFoundHandler(), true, service.Accounts{Store: asyncAccounts{}}, service.TeacherAsyncUpload{Files: m, Originals: m, Store: m})
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	mw.WriteField("title", "Synthetic")
	f, _ := mw.CreateFormFile("file", "test.pdf")
	f.Write([]byte("%PDF-1.7 synthetic"))
	mw.Close()
	r := httptest.NewRequest("POST", "/api/v1/teacher-information/extraction-tasks", &b)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.Header.Set("Idempotency-Key", "key")
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "teacher-token"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 503 || len(m.files) != 1 || m.doc.ID != "" || strings.Contains(w.Body.String(), "private") {
		t.Fatal("unavailable response or original retention incorrect")
	}
}
