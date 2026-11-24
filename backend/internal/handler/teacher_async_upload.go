package handler

import (
	"context"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"net/http"
	"strings"
	"time"
)

func WithTeacherAsyncUpload(next http.Handler, enabled bool, accounts service.Accounts, upload service.TeacherAsyncUpload) http.Handler {
	if !enabled {
		return next
	}
	const base = "/api/v1/teacher-information/extraction-tasks"
	secured := WithTeacherOriginalAuthorization(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			n3JSON(w, 400, "INVALID_ARGUMENT", nil)
			return
		}
		actor, _ := teacherOriginalActor(r.Context())
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		var result service.ExtractionTaskResult
		var err error
		status, code := 200, "OK"
		if r.URL.Path == base {
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", "POST")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			if !teacherUploadSameOrigin(r) {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			input, e := readTeacherUploadInput(w, r, actor)
			if e != nil {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			result, err = upload.Submit(ctx, input)
			status, code = 202, "ACCEPTED"
		} else {
			id := strings.TrimPrefix(r.URL.Path, base+"/")
			if id == "" || strings.Contains(id, "/") {
				n3JSON(w, 404, "NOT_FOUND", nil)
				return
			}
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", "GET")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			result, err = upload.Status(ctx, actor, id)
		}
		if err != nil {
			status, code = 503, "DEPENDENCY_UNAVAILABLE"
			switch {
			case errors.Is(err, service.ErrUploadInvalid):
				status, code = 400, "INVALID_ARGUMENT"
			case errors.Is(err, service.ErrUploadConflict):
				status, code = 409, "CONFLICT"
			case errors.Is(err, service.ErrUploadNotFound):
				status, code = 404, "NOT_FOUND"
			case errors.Is(err, repository.ErrExtractionForbidden):
				status, code = 403, "FORBIDDEN"
			}
			n3JSON(w, status, code, nil)
			return
		}
		if status == 202 {
			w.Header().Set("Location", base+"/"+result.ID)
			w.Header().Set("Retry-After", "2")
		}
		n3JSON(w, status, code, result)
	}), accounts)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == base || strings.HasPrefix(r.URL.Path, base+"/") {
			w.Header().Set("Cache-Control", "no-store")
			secured.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
