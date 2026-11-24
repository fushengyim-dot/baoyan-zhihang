package handler

import (
	"context"
	"errors"
	"group-platform/internal/service"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func WithTeacherUpload(next http.Handler, accounts service.Accounts, upload service.TeacherUpload) http.Handler {
	const base = "/api/v1/teacher-information/documents"
	secured := WithTeacherOriginalAuthorization(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, _ := teacherOriginalActor(r.Context())
		if r.URL.RawQuery != "" {
			n3JSON(w, 400, "INVALID_ARGUMENT", nil)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		var err error
		var data any
		status, code := 200, "OK"
		if r.URL.Path == base {
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", "POST")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			// Same-origin browser writes only. Missing Origin permits non-browser clients.
			if !teacherUploadSameOrigin(r) {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			input, e := readTeacherUploadInput(w, r, actor)
			if e != nil {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			data, err = upload.Submit(ctx, input)
			status, code = 201, "CREATED"
		} else {
			tail := strings.TrimPrefix(r.URL.Path, base+"/")
			if !strings.HasSuffix(tail, "/integrity") || strings.Count(tail, "/") != 1 {
				n3JSON(w, 404, "NOT_FOUND", nil)
				return
			}
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", "GET")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			err = upload.Integrity(ctx, actor, strings.TrimSuffix(tail, "/integrity"))
			data = map[string]bool{"intact": true}
		}
		if err != nil {
			status, code = 503, "DEPENDENCY_UNAVAILABLE"
			data = nil
			switch {
			case errors.Is(err, service.ErrUploadInvalid):
				status, code = 400, "INVALID_ARGUMENT"
			case errors.Is(err, service.ErrUploadConflict):
				status, code = 409, "CONFLICT"
			case errors.Is(err, service.ErrUploadNotFound):
				status, code = 404, "NOT_FOUND"
			}
		}
		n3JSON(w, status, code, data)
	}), accounts)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == base || strings.HasPrefix(r.URL.Path, base+"/") {
			secured.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func teacherUploadSameOrigin(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && u.User == nil && u.Host == r.Host && (u.Scheme == "http" || u.Scheme == "https") && u.Path == "" && u.RawQuery == "" && u.Fragment == ""
}

// Multipart temporaries are removed after bytes are read, never the staged original.
func readTeacherUploadInput(w http.ResponseWriter, r *http.Request, actor string) (service.TeacherUploadInput, error) {
	invalid := errors.New("invalid upload")
	empty := service.TeacherUploadInput{}
	r.Body = http.MaxBytesReader(w, r.Body, (25<<20)+(64<<10))
	err := r.ParseMultipartForm(1 << 20)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil || r.MultipartForm == nil {
		return empty, invalid
	}
	form := r.MultipartForm
	if len(form.Value) != 1 || len(form.Value["title"]) != 1 || len(form.File) != 1 || len(form.File["file"]) != 1 || len(r.Header.Values("Idempotency-Key")) != 1 {
		return empty, invalid
	}
	f, header, err := r.FormFile("file")
	if err != nil {
		return empty, invalid
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (25<<20)+1))
	if err != nil {
		return empty, invalid
	}
	return service.TeacherUploadInput{TeacherID: actor, Key: r.Header.Get("Idempotency-Key"), Title: form.Value["title"][0], FileName: header.Filename, Data: data}, nil
}
