package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"group-platform/internal/repository"
)

type accountStoreStub struct {
	repository.AccountStore
	credential         repository.AccountCredential
	usernameCredential repository.AccountCredential
	lookupErr          error
	usernameErr        error
	updatedHash        string
}

func (s accountStoreStub) CredentialByID(context.Context, string) (repository.AccountCredential, error) {
	return s.credential, s.lookupErr
}

func (s accountStoreStub) CredentialByUsername(context.Context, string) (repository.AccountCredential, error) {
	return s.usernameCredential, s.usernameErr
}

func (s *accountStoreStub) UpdatePassword(_ context.Context, _, passwordHash string) error {
	s.updatedHash = passwordHash
	return nil
}

func TestAccountUsernameAndPasswordBounds(t *testing.T) {
	for _, username := range []string{"abc", "A.B_9", strings.Repeat("a", 32)} {
		if _, err := normalizeUsername(username); err != nil {
			t.Errorf("valid username %q rejected: %v", username, err)
		}
	}
	for _, username := range []string{"ab", "bad name", "中文账号", strings.Repeat("a", 33)} {
		if _, err := normalizeUsername(username); err == nil {
			t.Errorf("invalid username %q accepted", username)
		}
	}
	if got, _ := normalizeUsername("Student_1"); got != "student_1" {
		t.Fatalf("username not normalized: %q", got)
	}
	if !validPassword("123456789012345") || !validPassword(strings.Repeat("学", 128)) {
		t.Fatal("password at an allowed boundary rejected")
	}
	if validPassword("12345678901234") || validPassword(strings.Repeat("a", 129)) {
		t.Fatal("password outside the allowed code point range accepted")
	}
	if !validPassword(" 1234567890123 ") {
		t.Fatal("password whitespace was unexpectedly normalized")
	}
}

func TestPasswordHashVerifiesAndUsesFreshSalt(t *testing.T) {
	password := "synthetic-test-password"
	first, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("equal passwords produced identical hashes")
	}
	if !verifyPassword(password, first) || verifyPassword("incorrect-test-password", first) {
		t.Fatal("password verification result was incorrect")
	}
	if verifyPassword(password, "malformed") {
		t.Fatal("malformed hash accepted")
	}
}

func TestAccountOperationsPreserveStoreFailures(t *testing.T) {
	want := errors.New("synthetic database failure")
	service := Accounts{Store: &accountStoreStub{lookupErr: want}}
	if err := service.ChangePassword(context.Background(), "synthetic-id", "valid-current-password", "valid-new-password-01"); !errors.Is(err, want) {
		t.Fatalf("password change hid storage failure: %v", err)
	}
	if err := service.DeleteOwn(context.Background(), "synthetic-id", "valid-current-password"); !errors.Is(err, want) {
		t.Fatalf("account deletion hid storage failure: %v", err)
	}
}

func TestAuthenticateNormalizesUsernameAndUsesGenericCredentialFailure(t *testing.T) {
	password := "synthetic-valid-password"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	store := &accountStoreStub{usernameCredential: repository.AccountCredential{
		ID: "synthetic-account-id", Username: "student_1", Role: "student", PasswordHash: hash, Active: true,
	}}
	accounts := Accounts{Store: store}
	identity, err := accounts.Authenticate(context.Background(), "Student_1", password)
	if err != nil {
		t.Fatalf("valid credentials rejected: %v", err)
	}
	if identity.ID != "synthetic-account-id" || identity.Username != "student_1" || identity.Role != "student" {
		t.Fatalf("unexpected authenticated identity: %+v", identity)
	}

	for name, stub := range map[string]*accountStoreStub{
		"wrong password": {usernameCredential: store.usernameCredential},
		"inactive account": {usernameCredential: repository.AccountCredential{
			ID: "synthetic-account-id", Username: "student_1", Role: "student", PasswordHash: hash, Active: false,
		}},
		"unknown account": {usernameErr: repository.ErrAccountNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			candidate := password
			if name == "wrong password" {
				candidate = "synthetic-wrong-password"
			}
			_, gotErr := (Accounts{Store: stub}).Authenticate(context.Background(), "student_1", candidate)
			if !errors.Is(gotErr, ErrInvalidCredentials) {
				t.Fatalf("got %v, want generic invalid credentials", gotErr)
			}
		})
	}
}

func TestChangePasswordUpdatesHashOnlyAfterCurrentPasswordVerification(t *testing.T) {
	current := "synthetic-current-password"
	next := "synthetic-next-password"
	hash, err := hashPassword(current)
	if err != nil {
		t.Fatal(err)
	}
	store := &accountStoreStub{credential: repository.AccountCredential{
		ID: "synthetic-account-id", Username: "student_1", Role: "student", PasswordHash: hash, Active: true,
	}}
	accounts := Accounts{Store: store}
	if err := accounts.ChangePassword(context.Background(), "synthetic-account-id", current, next); err != nil {
		t.Fatalf("valid password change failed: %v", err)
	}
	if store.updatedHash == "" || !verifyPassword(next, store.updatedHash) || verifyPassword(current, store.updatedHash) {
		t.Fatal("password change did not replace the credential with a hash of the new password")
	}

	store.updatedHash = ""
	if err := accounts.ChangePassword(context.Background(), "synthetic-account-id", "synthetic-wrong-current", next); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong current password returned %v", err)
	}
	if store.updatedHash != "" {
		t.Fatal("wrong current password changed the stored credential")
	}
}
