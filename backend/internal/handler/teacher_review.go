package handler

import (
	"context"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func WithTeacherReviews(next http.Handler, accounts service.Accounts, reviews service.TeacherReviews) http.Handler {
	const base = "/api/v1/teacher-information/documents/"
	answer := func(w http.ResponseWriter, data any, err error) {
		if err == nil {
			n3JSON(w, 200, "OK", data)
			return
		}
		status, code := 503, "DEPENDENCY_UNAVAILABLE"
		switch {
		case errors.Is(err, repository.ErrTeacherUploadNotFound):
			status, code = 404, "NOT_FOUND"
		case errors.Is(err, repository.ErrReviewConflict):
			status, code = 409, "CONFLICT"
		case errors.Is(err, service.ErrUploadInvalid):
			status, code = 400, "INVALID_ARGUMENT"
		}
		n3JSON(w, status, code, nil)
	}
	secure := WithTeacherOriginalAuthorization(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			n3JSON(w, 400, "INVALID_ARGUMENT", nil)
			return
		}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, base), "/")
		id, action := parts[0], parts[1]
		actor, _ := teacherOriginalActor(r.Context())
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		if action == "review" && r.Method == "GET" {
			data, err := reviews.Read(ctx, actor, id)
			answer(w, data, err)
			return
		}
		method := "POST"
		if action == "review" {
			method = "PUT"
		}
		if r.Method != method {
			allow := method
			if action == "review" {
				allow = "GET, PUT"
			}
			w.Header().Set("Allow", allow)
			n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
			return
		}
		if !teacherUploadSameOrigin(r) {
			n3JSON(w, 403, "FORBIDDEN", nil)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 512<<10)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if action == "review" {
			var input repository.ReviewInput
			if dec.Decode(&input) != nil || dec.Decode(&struct{}{}) != io.EOF {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			data, err := reviews.Correct(ctx, actor, id, input)
			answer(w, data, err)
			return
		}
		var input struct {
			Version int64 `json:"version"`
		}
		if dec.Decode(&input) != nil || dec.Decode(&struct{}{}) != io.EOF {
			n3JSON(w, 400, "INVALID_ARGUMENT", nil)
			return
		}
		data, err := reviews.Publish(ctx, actor, id, input.Version, action == "publish")
		answer(w, data, err)
	}), accounts)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 教师“知识库”页的数据源：我提交了哪些资料、各自在什么状态、已入库几个块。
		if r.URL.Path == "/api/v1/teacher-information/documents" {
			if r.Method != "GET" {
				w.Header().Set("Allow", "GET")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			if r.URL.RawQuery != "" {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			actor, role, err := accounts.Actor(r.Context(), accountCookie(r))
			if err != nil {
				if errors.Is(err, repository.ErrAccountNotFound) {
					n3JSON(w, 401, "UNAUTHORIZED", nil)
				} else {
					n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				}
				return
			}
			if role != "teacher" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			items, err := reviews.Documents(ctx, actor)
			if err != nil {
				answer(w, nil, err)
				return
			}
			n3JSON(w, 200, "OK", map[string]any{"items": items})
			return
		}
		if r.URL.Path == "/api/v1/published-documents" {
			_, _, err := accounts.Actor(r.Context(), accountCookie(r))
			if err != nil {
				if errors.Is(err, repository.ErrAccountNotFound) {
					n3JSON(w, 401, "UNAUTHORIZED", nil)
				} else {
					n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				}
				return
			}
			if r.Method != "GET" {
				w.Header().Set("Allow", "GET")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			values, err := url.ParseQuery(r.URL.RawQuery)
			if err != nil || len(values) != 1 || len(values["q"]) != 1 {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			data, err := reviews.Search(ctx, values.Get("q"))
			answer(w, data, err)
			return
		}
		if strings.HasPrefix(r.URL.Path, base) {
			parts := strings.Split(strings.TrimPrefix(r.URL.Path, base), "/")
			if len(parts) == 2 && (parts[1] == "review" || parts[1] == "publish" || parts[1] == "withdraw") {
				secure.ServeHTTP(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
