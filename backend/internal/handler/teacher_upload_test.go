package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"group-platform/internal/repository"
	"group-platform/internal/service"
)

// fixedTeacherOCR is deliberately a test-only dependency, never a runtime executable.
type fixedTeacherOCR struct {
	calls int
	err   error
}

func (o *fixedTeacherOCR) ExtractPNG(context.Context, []byte) (string, error) {
	o.calls++
	return "Synthetic admission notice", o.err
}

type uploadMemory struct {
	files     map[string][]byte
	docs      map[string]repository.TeacherOriginalReference
	saveErr   error
	lookupErr error
}

func (m *uploadMemory) Stage(_ context.Context, id string, data []byte) error {
	if _, ok := m.files[id]; ok {
		return errors.New("already exists")
	}
	m.files[id] = append([]byte(nil), data...)
	return nil
}
func (m *uploadMemory) Find(_ context.Context, actor, key string) (repository.TeacherOriginalReference, bool, error) {
	d, ok := m.docs[actor+"/"+key]
	return d, ok, m.lookupErr
}
func (m *uploadMemory) Save(_ context.Context, d repository.TeacherOriginalReference) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.docs[d.TeacherID+"/"+d.IdempotencyKey] = d
	return nil
}
func (m *uploadMemory) Integrity(_ context.Context, actor, id string) error {
	for _, d := range m.docs {
		if d.TeacherID == actor && d.ID == id {
			return nil
		}
	}
	return service.ErrUploadNotFound
}

func TestTeacherUploadNormalFailureBoundary(t *testing.T) {
	m := &uploadMemory{files: map[string][]byte{}, docs: map[string]repository.TeacherOriginalReference{}}
	o := &fixedTeacherOCR{}
	h := WithTeacherUpload(http.NotFoundHandler(), service.Accounts{Store: accountRoleStub{}}, service.TeacherUpload{Files: m, Store: m, OCR: o})
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	send := func(token, title, key string, body []byte, origin string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		if e := mw.WriteField("title", title); e != nil {
			t.Fatal(e)
		}
		f, e := mw.CreateFormFile("file", "synthetic.png")
		if e != nil {
			t.Fatal(e)
		}
		f.Write(body)
		mw.Close()
		r := httptest.NewRequest("POST", "/api/v1/teacher-information/documents", &buf)
		r.Header.Set("Content-Type", mw.FormDataContentType())
		r.Header.Set("Idempotency-Key", key)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if token != "" {
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: token})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, tc := range []struct {
		token string
		want  int
	}{{"", 401}, {"student-token", 403}} {
		w := send(tc.token, "Notice", "key", img.Bytes(), "")
		if w.Code != tc.want {
			t.Fatalf("role: %d", w.Code)
		}
	}
	if o.calls != 0 || len(m.files) != 0 {
		t.Fatal("unauthorized request reached extraction or storage")
	}
	for _, tc := range []struct {
		title, key string
		data       []byte
		origin     string
		want       int
	}{{"", "key", img.Bytes(), "", 400}, {"Notice", "../bad", img.Bytes(), "", 400}, {"Notice", "key", []byte("not PNG"), "", 400}, {"Notice", "key", img.Bytes(), "https://evil.invalid", 403}} {
		w := send("teacher-token", tc.title, tc.key, tc.data, tc.origin)
		if w.Code != tc.want {
			t.Fatalf("boundary: %d", w.Code)
		}
	}
	if o.calls != 0 || len(m.files) != 0 {
		t.Fatal("invalid request caused side effect")
	}
	w := send("teacher-token", "Notice", "key", img.Bytes(), "")
	if w.Code != 201 {
		t.Fatalf("upload: %d %s", w.Code, w.Body.String())
	}
	var response struct {
		Data service.TeacherUploadResult `json:"data"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &response); e != nil {
		t.Fatal(e)
	}
	if response.Data.ID == "" {
		t.Fatal("missing id")
	}
	w = send("teacher-token", "Notice", "key", img.Bytes(), "")
	if w.Code != 201 || len(m.files) != 1 || o.calls != 1 {
		t.Fatal("replay repeated extraction/storage")
	}
	w = send("teacher-token", "Changed", "key", img.Bytes(), "")
	if w.Code != 409 {
		t.Fatal("conflict accepted")
	}
	r := httptest.NewRequest("GET", "/api/v1/teacher-information/documents/"+response.Data.ID+"/integrity", nil)
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "teacher-token"})
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal("integrity route failed")
	}
	m.saveErr = repository.ErrOriginalCommitUnknown
	w = send("teacher-token", "Notice", "unknown", img.Bytes(), "")
	if w.Code != 503 || len(m.files) != 2 || len(m.docs) != 1 {
		t.Fatal("unknown commit lost original or reported success")
	}
	m.saveErr = errors.New("private database details")
	w = send("teacher-token", "Notice", "failure", img.Bytes(), "")
	if w.Code != 503 || len(m.files) != 3 || bytes.Contains(w.Body.Bytes(), []byte("private")) {
		t.Fatal("failure retention/redaction")
	}
	o.err = errors.New("OCR failed")
	w = send("teacher-token", "Notice", "ocr-fail", img.Bytes(), "")
	if w.Code != 503 || len(m.files) != 3 {
		t.Fatal("failed extraction wrote original")
	}
}
