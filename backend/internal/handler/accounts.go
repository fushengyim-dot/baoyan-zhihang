package handler

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

func WithAccountAuth(next http.Handler, enabled bool, accounts service.Accounts, n3 service.N3, loggers ...*slog.Logger) http.Handler {
	if !enabled {
		return next
	}
	accountN3 := WithN3(next, true, n3)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/synthetic-sessions" || r.URL.Path == "/api/v1/synthetic-sessions/current" || r.URL.Path == "/api/v1/synthetic-accounts/me" {
			n3JSON(w, http.StatusNotFound, "NOT_FOUND", nil)
			return
		}
		if !isAccountRoute(r.URL.Path) {
			accountN3.ServeHTTP(w, r)
			return
		}
		started := time.Now()
		status := &n3StatusWriter{ResponseWriter: w}
		w = status
		defer func() {
			if len(loggers) > 0 && loggers[0] != nil {
				loggers[0].Info("request", "module", "http", "request_id", w.Header().Get("X-Request-ID"), "method", r.Method, "route", "account-auth", "status", status.status, "duration_ms", time.Since(started).Milliseconds())
			}
		}()
		if r.URL.RawQuery != "" {
			n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
			return
		}
		if r.URL.Path == "/api/v1/account-auth-mode" {
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", http.MethodGet)
				n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
				return
			}
			n3JSON(w, http.StatusOK, "OK", map[string]string{"mode": "account"})
			return
		}
		if r.URL.Path == "/api/v1/accounts" {
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", http.MethodPost)
				n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
				return
			}
			var in struct {
				Username string `json:"username"`
				Password string `json:"password"`
			}
			if !n3Decode(w, r, &in) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			err := accounts.RegisterStudent(r.Context(), in.Username, in.Password)
			if errors.Is(err, service.ErrInvalidAccountInput) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			if err != nil && !errors.Is(err, repository.ErrUsernameTaken) {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			n3JSON(w, http.StatusOK, "OK", map[string]string{"message": "如果账号名可用，注册已完成；如果已有账号，请直接登录。"})
			return
		}
		if r.URL.Path == "/api/v1/sessions" {
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", http.MethodPost)
				n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
				return
			}
			var in struct {
				Username string `json:"username"`
				Password string `json:"password"`
			}
			if !n3Decode(w, r, &in) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			identity, err := accounts.Authenticate(r.Context(), in.Username, in.Password)
			if errors.Is(err, service.ErrInvalidCredentials) {
				n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
				return
			}
			if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			tokenBytes := make([]byte, 32)
			if _, err = rand.Read(tokenBytes); err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			token := hex.EncodeToString(tokenBytes)
			previous := accountCookie(r)
			if err = accounts.CreateSession(r.Context(), identity.ID, token, previous); err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			setAccountCookie(w, r, token, 1800)
			n3JSON(w, http.StatusOK, "OK", identity)
			return
		}
		token := accountCookie(r)
		if r.URL.Path == "/api/v1/sessions/current" {
			if r.Method != http.MethodDelete {
				w.Header().Set("Allow", http.MethodDelete)
				n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
				return
			}
			if token != "" && accounts.RevokeSession(r.Context(), token) != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			clearAccountCookie(w, r)
			n3JSON(w, http.StatusOK, "OK", nil)
			return
		}
		id, role, err := accounts.Actor(r.Context(), token)
		if err != nil {
			clearAccountCookie(w, r)
			if errors.Is(err, repository.ErrAccountNotFound) {
				n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			} else {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
			}
			return
		}
		switch r.URL.Path {
		case "/api/v1/accounts/me":
			switch r.Method {
			case http.MethodGet:
				identity, err := accounts.Current(r.Context(), id)
				if errors.Is(err, repository.ErrAccountNotFound) {
					n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
				} else if err != nil {
					n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				} else {
					n3JSON(w, http.StatusOK, "OK", identity)
				}
			case http.MethodDelete:
				var in struct {
					Password string `json:"password"`
				}
				if !n3Decode(w, r, &in) {
					n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
					return
				}
				if err := accounts.DeleteOwn(r.Context(), id, in.Password); errors.Is(err, service.ErrInvalidCredentials) {
					n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
				} else if err != nil {
					n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
				} else {
					clearAccountCookie(w, r)
					n3JSON(w, http.StatusOK, "OK", nil)
				}
			default:
				w.Header().Set("Allow", "GET, DELETE")
				n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
			}
		case "/api/v1/accounts/me/password":
			if r.Method != http.MethodPut {
				w.Header().Set("Allow", http.MethodPut)
				n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
				return
			}
			var in struct {
				CurrentPassword string `json:"current_password"`
				NewPassword     string `json:"new_password"`
			}
			if !n3Decode(w, r, &in) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
				return
			}
			if err := accounts.ChangePassword(r.Context(), id, in.CurrentPassword, in.NewPassword); errors.Is(err, service.ErrInvalidCredentials) {
				n3JSON(w, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			} else if errors.Is(err, service.ErrInvalidAccountInput) {
				n3JSON(w, http.StatusBadRequest, "INVALID_ARGUMENT", nil)
			} else if err != nil {
				n3JSON(w, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				clearAccountCookie(w, r)
				n3JSON(w, http.StatusOK, "OK", nil)
			}
		default:
			if role != "student" && role != "teacher" {
				n3JSON(w, http.StatusForbidden, "FORBIDDEN", nil)
				return
			}
			// The N3 handler resolves the account session from its own account-session adapter.
			accountN3.ServeHTTP(w, r)
		}
	})
}

func isAccountRoute(path string) bool {
	return path == "/api/v1/account-auth-mode" || path == "/api/v1/accounts" || strings.HasPrefix(path, "/api/v1/accounts/") || path == "/api/v1/sessions" || path == "/api/v1/sessions/current"
}

func accountCookie(r *http.Request) string {
	cookie, err := r.Cookie("n3_session")
	if err != nil {
		return ""
	}
	return cookie.Value
}

func setAccountCookie(w http.ResponseWriter, r *http.Request, token string, age int) {
	http.SetCookie(w, &http.Cookie{Name: "n3_session", Value: token, Path: "/api/v1", HttpOnly: true, Secure: secureRequest(r), SameSite: http.SameSiteStrictMode, MaxAge: age})
}

func clearAccountCookie(w http.ResponseWriter, r *http.Request) {
	setAccountCookie(w, r, "", -1)
}

// secureRequest reports whether the browser reached us over HTTPS, either directly
// or through the reverse proxy in front of the API. The cookie is only marked Secure
// in that case so plain-HTTP local development keeps working.
func secureRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}
