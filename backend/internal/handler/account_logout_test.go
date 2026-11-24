package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"group-platform/internal/repository"
	"group-platform/internal/service"
)

type accountLogoutStore struct {
	repository.AccountStore
	token     string
	active    bool
	revokeErr error
}

func (s *accountLogoutStore) RevokeAccountSession(_ context.Context, token string) error {
	if token != s.token {
		return errors.New("unexpected token")
	}
	if s.revokeErr != nil {
		return s.revokeErr
	}
	s.active = false
	return nil
}

func (s *accountLogoutStore) ResolveAccountSession(_ context.Context, token string) (string, string, error) {
	if token != s.token || !s.active {
		return "", "", repository.ErrAccountNotFound
	}
	return "student-1", "student", nil
}

func (s *accountLogoutStore) CredentialByID(context.Context, string) (repository.AccountCredential, error) {
	return repository.AccountCredential{ID: "student-1", Username: "student_1", Role: "student", Active: true}, nil
}

func accountHandlerForLogout(store *accountLogoutStore) http.Handler {
	accounts := service.Accounts{Store: store}
	accountN3 := service.N3{Store: service.AccountSessionStore{N3Store: &fakeN3{}, Accounts: store}}
	return WithAccountAuth(http.NotFoundHandler(), true, accounts, accountN3)
}

func TestAccountLogoutNormalRevokesSessionAndClearsCookie(t *testing.T) {
	store := &accountLogoutStore{token: "synthetic-session-token", active: true}
	h := accountHandlerForLogout(store)

	logout := httptest.NewRequest(http.MethodDelete, "/api/v1/sessions/current", nil)
	logout.AddCookie(&http.Cookie{Name: "n3_session", Value: store.token})
	logoutResult := httptest.NewRecorder()
	h.ServeHTTP(logoutResult, logout)
	if logoutResult.Code != http.StatusOK || !strings.Contains(logoutResult.Body.String(), `"code":"OK"`) {
		t.Fatalf("logout response status=%d body=%s", logoutResult.Code, logoutResult.Body.String())
	}
	if store.active {
		t.Fatal("logout did not revoke the server-side session")
	}
	cleared := logoutResult.Result().Cookies()
	if len(cleared) != 1 || cleared[0].Name != "n3_session" || cleared[0].Value != "" || cleared[0].Path != "/api/v1" || !cleared[0].HttpOnly || cleared[0].SameSite != http.SameSiteStrictMode || cleared[0].MaxAge >= 0 {
		t.Fatalf("logout cookie was not safely cleared: %+v", cleared)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/accounts/me", nil)
	request.AddCookie(&http.Cookie{Name: "n3_session", Value: store.token})
	result := httptest.NewRecorder()
	h.ServeHTTP(result, request)
	if result.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session status=%d want=%d", result.Code, http.StatusUnauthorized)
	}
}

func TestAccountLogoutFailureKeepsCookieWhenRevocationFails(t *testing.T) {
	store := &accountLogoutStore{token: "synthetic-session-token", active: true, revokeErr: errors.New("synthetic database failure")}
	h := accountHandlerForLogout(store)
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/sessions/current", nil)
	request.AddCookie(&http.Cookie{Name: "n3_session", Value: store.token})
	result := httptest.NewRecorder()
	h.ServeHTTP(result, request)
	if result.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d want=%d", result.Code, http.StatusServiceUnavailable)
	}
	if strings.Contains(result.Body.String(), "synthetic database failure") {
		t.Fatal("internal storage error was exposed")
	}
	if len(result.Result().Cookies()) != 0 {
		t.Fatal("cookie was cleared even though server-side revocation failed")
	}
	if !store.active {
		t.Fatal("failed revocation unexpectedly changed server-side session state")
	}
}
