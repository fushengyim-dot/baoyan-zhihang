package handler

import (
	"context"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"io"
	"net/http"
	"strings"
	"time"
)

type catalogService interface {
	Create(context.Context, string, string, repository.CatalogInput) (repository.CatalogRecord, error)
	Update(context.Context, string, string, int, repository.CatalogInput) (repository.CatalogRecord, error)
	Publish(context.Context, string, string, int, bool) (repository.CatalogRecord, error)
	TeacherList(context.Context) ([]repository.CatalogRecord, error)
	PublicList(context.Context) ([]repository.CatalogRecord, error)
}

func WithTeacherCatalog(next http.Handler, accounts service.Accounts, catalog catalogService) http.Handler {
	const base = "/api/v1/teacher/catalog"
	secured := WithTeacherOriginalAuthorization(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			n3JSON(w, 400, "INVALID_ARGUMENT", nil)
			return
		}
		actor, _ := teacherOriginalActor(r.Context())
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if r.URL.Path == base {
			if r.Method == http.MethodGet {
				items, err := catalog.TeacherList(ctx)
				catalogResponse(w, items, err)
				return
			}
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", "GET, POST")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			if !teacherUploadSameOrigin(r) {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			if len(r.Header.Values("Idempotency-Key")) != 1 {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			var in repository.CatalogInput
			if !catalogDecode(w, r, &in) {
				return
			}
			record, err := catalog.Create(ctx, actor, r.Header.Get("Idempotency-Key"), in)
			if err == nil {
				n3JSON(w, 201, "CREATED", record)
			} else {
				catalogResponse(w, nil, err)
			}
			return
		}
		tail := strings.TrimPrefix(r.URL.Path, base+"/")
		parts := strings.Split(tail, "/")
		if tail == r.URL.Path || len(parts) < 1 || len(parts) > 2 || parts[0] == "" {
			n3JSON(w, 404, "NOT_FOUND", nil)
			return
		}
		id := parts[0]
		if len(parts) == 2 && (parts[1] == "publish" || parts[1] == "withdraw") {
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", "POST")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			if !teacherUploadSameOrigin(r) {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			var in struct {
				Version int `json:"version"`
			}
			if !catalogDecode(w, r, &in) {
				return
			}
			record, err := catalog.Publish(ctx, actor, id, in.Version, parts[1] == "publish")
			catalogResponse(w, record, err)
			return
		}
		if len(parts) != 1 {
			n3JSON(w, 404, "NOT_FOUND", nil)
			return
		}
		if r.Method != http.MethodPut {
			w.Header().Set("Allow", "PUT")
			n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
			return
		}
		if !teacherUploadSameOrigin(r) {
			n3JSON(w, 403, "FORBIDDEN", nil)
			return
		}
		var in struct {
			Version int `json:"version"`
			repository.CatalogInput
		}
		if !catalogDecode(w, r, &in) {
			return
		}
		record, err := catalog.Update(ctx, actor, id, in.Version, in.CatalogInput)
		catalogResponse(w, record, err)
	}), accounts)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/public-catalog" {
			if r.URL.RawQuery != "" {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", "GET")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			items, err := catalog.PublicList(ctx)
			catalogResponse(w, items, err)
			return
		}
		if r.URL.Path == base || strings.HasPrefix(r.URL.Path, base+"/") {
			secured.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func catalogDecode(w http.ResponseWriter, r *http.Request, out any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(out) != nil || dec.Decode(&struct{}{}) != io.EOF {
		n3JSON(w, 400, "INVALID_ARGUMENT", nil)
		return false
	}
	return true
}
func catalogResponse(w http.ResponseWriter, data any, err error) {
	if err == nil {
		n3JSON(w, 200, "OK", data)
		return
	}
	status, code := 503, "DEPENDENCY_UNAVAILABLE"
	switch {
	case errors.Is(err, service.ErrCatalogInvalid):
		status, code = 400, "INVALID_ARGUMENT"
	case errors.Is(err, service.ErrCatalogConflict), errors.Is(err, service.ErrCatalogKeyConflict):
		status, code = 409, "CONFLICT"
	case errors.Is(err, service.ErrCatalogNotFound):
		status, code = 404, "NOT_FOUND"
	}
	n3JSON(w, status, code, nil)
}
