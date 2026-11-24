package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccountRouteLogOmitsUntrustedQuery(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	h := WithAccountAuth(http.NotFoundHandler(), true, service.Accounts{}, service.N3{}, logger)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/account-auth-mode?secret=synthetic-private-marker", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want=%d", w.Code, http.StatusBadRequest)
	}
	if strings.Contains(output.String(), "synthetic-private-marker") || strings.Contains(output.String(), "secret=") {
		t.Fatal("request query leaked into account route log")
	}
}

type accountResolverStub struct {
	repository.AccountStore
	err error
}

func (s accountResolverStub) ResolveAccountSession(context.Context, string) (string, string, error) {
	return "", "", s.err
}

func TestAccountAuthDistinguishesMissingSessionFromStoreFailure(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "missing account session", err: repository.ErrAccountNotFound, want: http.StatusUnauthorized},
		{name: "database unavailable", err: errors.New("synthetic database failure"), want: http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := accountResolverStub{err: tt.err}
			accounts := service.Accounts{Store: store}
			accountN3 := service.N3{Store: service.AccountSessionStore{N3Store: &fakeN3{}, Accounts: store}}
			h := WithAccountAuth(http.NotFoundHandler(), true, accounts, accountN3)
			r := httptest.NewRequest(http.MethodGet, "/api/v1/accounts/me", nil)
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: "synthetic-token"})
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Fatalf("status=%d, want %d", w.Code, tt.want)
			}
		})
	}
}

type accountRoleStub struct{ repository.AccountStore }

func (accountRoleStub) ResolveAccountSession(_ context.Context, token string) (string, string, error) {
	switch token {
	case "student-token":
		return "student-1", "student", nil
	case "teacher-token":
		return "teacher-1", "teacher", nil
	default:
		return "", "", repository.ErrAccountNotFound
	}
}

func TestAccountModeTeacherEndpointRoleBoundary(t *testing.T) {
	store := accountRoleStub{}
	n3 := service.N3{Store: service.AccountSessionStore{N3Store: &fakeN3{}, Accounts: store}}
	h := WithAccountAuth(http.NotFoundHandler(), true, service.Accounts{Store: store}, n3)
	for _, tc := range []struct {
		name, token string
		want        int
	}{
		{"anonymous", "", http.StatusUnauthorized},
		{"student denied", "student-token", http.StatusForbidden},
		{"teacher allowed", "teacher-token", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/student-profiles", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d", w.Code, tc.want)
			}
		})
	}
}

func TestAccountModeProtectsCrossOwnerReportsAndTeacherWriteScope(t *testing.T) {
	data := &fakeN3{
		reports: map[string][]byte{
			"own-report":   []byte(`{"summary":"synthetic-own-report"}`),
			"other-report": []byte(`{"summary":"synthetic-other-private-report"}`),
		},
		reportOwners: map[string]string{"own-report": "student-1", "other-report": "student-2"},
	}
	store := accountRoleStub{}
	n3 := service.N3{Store: service.AccountSessionStore{N3Store: data, Accounts: store}}
	h := WithAccountAuth(http.NotFoundHandler(), true, service.Accounts{Store: store}, n3)

	for _, tc := range []struct {
		name, token, report string
		want                int
		bodyMustContain     string
		bodyMustNotContain  string
	}{
		{name: "student reads own report", token: "student-token", report: "own-report", want: http.StatusOK, bodyMustContain: "synthetic-own-report"},
		{name: "student cannot read another account report", token: "student-token", report: "other-report", want: http.StatusNotFound, bodyMustNotContain: "synthetic-other-private-report"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/location-reports/"+tc.report, nil)
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d", w.Code, tc.want)
			}
			if tc.bodyMustContain != "" && !strings.Contains(w.Body.String(), tc.bodyMustContain) {
				t.Fatalf("response omitted own report: %s", w.Body.String())
			}
			if tc.bodyMustNotContain != "" && strings.Contains(w.Body.String(), tc.bodyMustNotContain) {
				t.Fatal("cross-owner report content was returned")
			}
		})
	}

	teacherWrite := httptest.NewRequest(http.MethodPost, "/api/v1/student-profiles", strings.NewReader(`{}`))
	teacherWrite.AddCookie(&http.Cookie{Name: "n3_session", Value: "teacher-token"})
	teacherWrite.Header.Set("Idempotency-Key", "synthetic-profile-key")
	writeResult := httptest.NewRecorder()
	h.ServeHTTP(writeResult, teacherWrite)
	if writeResult.Code != http.StatusForbidden {
		t.Fatalf("teacher write status=%d want=%d", writeResult.Code, http.StatusForbidden)
	}
	if data.profile != nil {
		t.Fatal("teacher role reached the student profile write store")
	}
}

type accountRegistrationStub struct {
	repository.AccountStore
	err          error
	calls        int
	username     string
	passwordHash string
}

func (s *accountRegistrationStub) RegisterStudent(_ context.Context, _, username, passwordHash string) error {
	s.calls++
	s.username = username
	s.passwordHash = passwordHash
	return s.err
}

func TestAccountRegistrationDoesNotRevealDuplicateUsername(t *testing.T) {
	type responseEnvelope struct {
		Code string `json:"code"`
		Data struct {
			Message string `json:"message"`
		} `json:"data"`
	}
	results := make([]responseEnvelope, 0, 2)
	for _, duplicateErr := range []error{nil, repository.ErrUsernameTaken} {
		store := &accountRegistrationStub{err: duplicateErr}
		h := WithAccountAuth(http.NotFoundHandler(), true, service.Accounts{Store: store}, service.N3{})
		r := httptest.NewRequest(http.MethodPost, "/api/v1/accounts", strings.NewReader(`{"username":"Student_1","password":"synthetic-valid-password"}`))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK || store.calls != 1 {
			t.Fatalf("status=%d register calls=%d", w.Code, store.calls)
		}
		if store.username != "student_1" || !strings.HasPrefix(store.passwordHash, "$argon2id$") {
			t.Fatalf("registration did not normalize username and hash password: username=%q", store.username)
		}
		var result responseEnvelope
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		results = append(results, result)
	}
	if results[0].Code != results[1].Code || results[0].Data.Message != results[1].Data.Message {
		t.Fatalf("registration response disclosed duplicate status: new=%+v duplicate=%+v", results[0], results[1])
	}
}

func TestAccountRegistrationRejectsCallerSelectedRoleBeforePersistence(t *testing.T) {
	store := &accountRegistrationStub{}
	h := WithAccountAuth(http.NotFoundHandler(), true, service.Accounts{Store: store}, service.N3{})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/accounts", strings.NewReader(`{"username":"student-1","password":"synthetic-valid-password","role":"teacher"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want=%d", w.Code, http.StatusBadRequest)
	}
	if store.calls != 0 {
		t.Fatalf("registration reached persistence %d times for caller-selected role", store.calls)
	}
}
