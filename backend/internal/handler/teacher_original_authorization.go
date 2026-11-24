package handler

import (
	"context"
	"errors"
	"net/http"

	"group-platform/internal/repository"
	"group-platform/internal/service"
)

type teacherOriginalActorKey struct{}

func teacherOriginalActor(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(teacherOriginalActorKey{}).(string)
	return id, ok && id != ""
}

// WithTeacherOriginalAuthorization gates a teacher-only handler using the
// server-side account session, never a role supplied by the request.
func WithTeacherOriginalAuthorization(next http.Handler, accounts service.Accounts) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, role, err := accounts.Actor(r.Context(), accountCookie(r))
		if err != nil {
			if errors.Is(err, repository.ErrAccountNotFound) {
				n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			} else {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
			}
			return
		}
		if role != "teacher" || id == "" {
			n3JSON(w, http.StatusForbidden, "FORBIDDEN", nil)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), teacherOriginalActorKey{}, id)))
	})
}
