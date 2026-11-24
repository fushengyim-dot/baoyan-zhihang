package handler

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
)

const accountTestPassword = "synthetic-session-password"

type accountSessionRotationStore struct {
	repository.AccountStore
	createErr     error
	createCalls   int
	createdID     string
	createdToken  string
	previousToken string
	revokedTokens []string
}

func (s *accountSessionRotationStore) CredentialByUsername(context.Context, string) (repository.AccountCredential, error) {
	salt := []byte("0123456789abcdef")
	key := argon2.IDKey([]byte(accountTestPassword), salt, 2, 19*1024, 1, 32)
	encoded := fmt.Sprintf("$argon2id$v=19$m=19456,t=2,p=1$%s$%s", base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
	return repository.AccountCredential{ID: "student-1", Username: "student_1", Role: "student", PasswordHash: encoded, Active: true}, nil
}

func (s *accountSessionRotationStore) CreateAccountSession(_ context.Context, id, token, previous string) error {
	s.createCalls++
	s.createdID = id
	s.createdToken = token
	s.previousToken = previous
	return s.createErr
}

func (s *accountSessionRotationStore) RevokeAccountSession(_ context.Context, token string) error {
	s.revokedTokens = append(s.revokedTokens, token)
	return nil
}

func accountSessionLoginHandler(store *accountSessionRotationStore) http.Handler {
	accounts := service.Accounts{Store: store}
	sessions := service.AccountSessionStore{Accounts: store}
	return WithAccountAuth(http.NotFoundHandler(), true, accounts, service.N3{Store: sessions})
}

func accountSessionLoginRequest() *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", strings.NewReader(`{"username":"student_1","password":"`+accountTestPassword+`"}`))
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "existing-session-token"})
	return r
}

func TestAccountLoginRotatesPriorSessionAfterReplacementPersists(t *testing.T) {
	store := &accountSessionRotationStore{}
	w := httptest.NewRecorder()
	accountSessionLoginHandler(store).ServeHTTP(w, accountSessionLoginRequest())
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d want=%d body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	if store.createCalls != 1 || store.createdID != "student-1" || store.previousToken != "existing-session-token" {
		t.Fatalf("replacement session was not persisted with the prior token: %+v", store)
	}
	if len(store.revokedTokens) != 0 {
		t.Fatalf("prior session was revoked outside the replacement transaction: %v", store.revokedTokens)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "n3_session" || cookies[0].Value == "existing-session-token" {
		t.Fatalf("replacement cookie missing or unchanged: %+v", cookies)
	}
	if !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].MaxAge != 1800 {
		t.Fatalf("replacement cookie flags are incorrect: %+v", cookies[0])
	}
}

func TestFailedAccountLoginRotationDoesNotRevokePriorSession(t *testing.T) {
	store := &accountSessionRotationStore{createErr: errors.New("synthetic session store failure")}
	w := httptest.NewRecorder()
	accountSessionLoginHandler(store).ServeHTTP(w, accountSessionLoginRequest())
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d want=%d body=%s", w.Code, http.StatusServiceUnavailable, w.Body.String())
	}
	if store.createCalls != 1 || store.previousToken != "existing-session-token" {
		t.Fatalf("failed rotation did not attempt the atomic replacement: %+v", store)
	}
	if len(store.revokedTokens) != 0 {
		t.Fatalf("failed replacement revoked the prior session first: %v", store.revokedTokens)
	}
	if cookies := w.Result().Cookies(); len(cookies) != 0 {
		t.Fatalf("failed rotation issued a cookie: %+v", cookies)
	}
}
