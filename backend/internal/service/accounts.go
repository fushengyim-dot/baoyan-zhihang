package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"group-platform/internal/repository"
)

type Accounts struct{ Store repository.AccountStore }

type AccountSessionStore struct {
	repository.N3Store
	Accounts repository.AccountStore
}

func (s AccountSessionStore) CreateSession(ctx context.Context, id, token string) error {
	return s.Accounts.CreateAccountSession(ctx, id, token, "")
}
func (s AccountSessionStore) RevokeSession(ctx context.Context, token string) error {
	return s.Accounts.RevokeAccountSession(ctx, token)
}
func (s AccountSessionStore) ResolveSession(ctx context.Context, token string) (string, string, error) {
	return s.Accounts.ResolveAccountSession(ctx, token)
}

func (s AccountSessionStore) SaveVolunteerPlan(ctx context.Context, owner, key, requestHash, id string, body []byte) (string, int, error) {
	store, ok := s.N3Store.(repository.StudentVolunteerPlanStore)
	if !ok {
		return "", 0, errors.New("volunteer plan store unavailable")
	}
	return store.SaveVolunteerPlan(ctx, owner, key, requestHash, id, body)
}
func (s AccountSessionStore) OwnVolunteerPlan(ctx context.Context, owner string) ([]byte, error) {
	store, ok := s.N3Store.(repository.StudentVolunteerPlanStore)
	if !ok {
		return nil, errors.New("volunteer plan store unavailable")
	}
	return store.OwnVolunteerPlan(ctx, owner)
}
func (s AccountSessionStore) TeacherVolunteerPlans(ctx context.Context, limit int) ([][]byte, error) {
	store, ok := s.N3Store.(repository.StudentVolunteerPlanStore)
	if !ok {
		return nil, errors.New("volunteer plan store unavailable")
	}
	return store.TeacherVolunteerPlans(ctx, limit)
}
func (s AccountSessionStore) RecordAudit(ctx context.Context, event repository.AuditEvent) error {
	store, ok := s.N3Store.(repository.AuditStore)
	if !ok {
		return errors.New("audit store unavailable")
	}
	return store.RecordAudit(ctx, event)
}

func (s AccountSessionStore) TeacherAuditEvents(ctx context.Context, filter repository.AuditFilter, limit int) ([]repository.AuditEvent, error) {
	store, ok := s.N3Store.(repository.AuditStore)
	if !ok {
		return nil, errors.New("audit store unavailable")
	}
	return store.TeacherAuditEvents(ctx, filter, limit)
}

func (s AccountSessionStore) TeacherVolunteerSnapshots(ctx context.Context, limit int) ([]repository.TeacherVolunteerSnapshot, error) {
	store, ok := s.N3Store.(repository.TeacherVolunteerOverviewStore)
	if !ok {
		return nil, errors.New("teacher volunteer overview store unavailable")
	}
	return store.TeacherVolunteerSnapshots(ctx, limit)
}

func (s AccountSessionStore) TeacherVolunteerSnapshot(ctx context.Context, studentID string) (repository.TeacherVolunteerSnapshot, error) {
	store, ok := s.N3Store.(repository.TeacherVolunteerOverviewStore)
	if !ok {
		return repository.TeacherVolunteerSnapshot{}, errors.New("teacher volunteer overview store unavailable")
	}
	return store.TeacherVolunteerSnapshot(ctx, studentID)
}

func (s AccountSessionStore) UpdateVolunteerSystem(ctx context.Context, owner, key, requestHash, id string, apply func([]byte) ([]byte, error)) (string, int, error) {
	store, ok := s.N3Store.(repository.StudentVolunteerSystemStore)
	if !ok {
		return "", 0, errors.New("volunteer simulation store unavailable")
	}
	return store.UpdateVolunteerSystem(ctx, owner, key, requestHash, id, apply)
}
func (s AccountSessionStore) TeacherInteractions(ctx context.Context, studentID string, limit int) ([][]byte, error) {
	store, ok := s.N3Store.(repository.StudentInteractionStore)
	if !ok {
		return nil, errors.New("student interaction store unavailable")
	}
	return store.TeacherInteractions(ctx, studentID, limit)
}
func (s AccountSessionStore) RecordInformationSearch(ctx context.Context, owner, key, requestHash string, resultCount int) error {
	store, ok := s.N3Store.(repository.StudentInteractionStore)
	if !ok {
		return errors.New("student interaction store unavailable")
	}
	return store.RecordInformationSearch(ctx, owner, key, requestHash, resultCount)
}
func (s AccountSessionStore) LatestOwnReport(ctx context.Context, owner string) ([]byte, error) {
	store, ok := s.N3Store.(repository.StudentPositioningReadStore)
	if !ok {
		return nil, errors.New("student positioning read store unavailable")
	}
	return store.LatestOwnReport(ctx, owner)
}

type AccountIdentity struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

var (
	ErrInvalidAccountInput = errors.New("invalid account input")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	usernamePattern        = regexp.MustCompile(`^[A-Za-z0-9._-]{3,32}$`)
)

const (
	passwordMinCodePoints = 15
	passwordMaxCodePoints = 128
	argonMemoryKiB        = 19 * 1024
	argonIterations       = 2
	argonParallelism      = 1
	argonSaltBytes        = 16
	argonKeyBytes         = 32
)

func normalizeUsername(username string) (string, error) {
	if !usernamePattern.MatchString(username) {
		return "", ErrInvalidAccountInput
	}
	return strings.ToLower(username), nil
}

func validPassword(password string) bool {
	if !utf8.ValidString(password) {
		return false
	}
	length := utf8.RuneCountInString(password)
	return length >= passwordMinCodePoints && length <= passwordMaxCodePoints
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonIterations, argonMemoryKiB, argonParallelism, argonKeyBytes)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argonMemoryKiB, argonIterations, argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=19456,t=2,p=1" {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != argonSaltBytes {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) != argonKeyBytes {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, argonIterations, argonMemoryKiB, argonParallelism, argonKeyBytes)
	return subtle.ConstantTimeCompare(got, want) == 1
}

func (a Accounts) RegisterStudent(ctx context.Context, username, password string) error {
	normalized, err := normalizeUsername(username)
	if err != nil || !validPassword(password) {
		return ErrInvalidAccountInput
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	id, err := randomID()
	if err != nil {
		return err
	}
	return a.Store.RegisterStudent(ctx, id, normalized, hash)
}

func (a Accounts) Authenticate(ctx context.Context, username, password string) (AccountIdentity, error) {
	normalized, err := normalizeUsername(username)
	if err != nil || !validPassword(password) {
		_ = verifyPassword(password, dummyPasswordHash)
		return AccountIdentity{}, ErrInvalidCredentials
	}
	credential, err := a.Store.CredentialByUsername(ctx, normalized)
	if errors.Is(err, repository.ErrAccountNotFound) {
		_ = verifyPassword(password, dummyPasswordHash)
		return AccountIdentity{}, ErrInvalidCredentials
	}
	if err != nil {
		return AccountIdentity{}, err
	}
	if !verifyPassword(password, credential.PasswordHash) || !credential.Active {
		return AccountIdentity{}, ErrInvalidCredentials
	}
	return AccountIdentity{ID: credential.ID, Username: credential.Username, Role: credential.Role}, nil
}

const dummyPasswordHash = "$argon2id$v=19$m=19456,t=2,p=1$MDEyMzQ1Njc4OWFiY2RlZg$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func (a Accounts) CreateSession(ctx context.Context, id, token, previousToken string) error {
	return a.Store.CreateAccountSession(ctx, id, token, previousToken)
}
func (a Accounts) Actor(ctx context.Context, token string) (string, string, error) {
	return a.Store.ResolveAccountSession(ctx, token)
}
func (a Accounts) RevokeSession(ctx context.Context, token string) error {
	return a.Store.RevokeAccountSession(ctx, token)
}
func (a Accounts) RevokeSessions(ctx context.Context, id string) error {
	return a.Store.RevokeAccountSessions(ctx, id)
}
func (a Accounts) Current(ctx context.Context, id string) (AccountIdentity, error) {
	credential, err := a.Store.CredentialByID(ctx, id)
	if err != nil {
		return AccountIdentity{}, err
	}
	if !credential.Active {
		return AccountIdentity{}, repository.ErrAccountNotFound
	}
	return AccountIdentity{ID: credential.ID, Username: credential.Username, Role: credential.Role}, nil
}
func (a Accounts) ChangePassword(ctx context.Context, id, current, next string) error {
	if !validPassword(current) || !validPassword(next) {
		return ErrInvalidAccountInput
	}
	credential, err := a.Store.CredentialByID(ctx, id)
	if err != nil {
		return err
	}
	if !credential.Active || !verifyPassword(current, credential.PasswordHash) {
		return ErrInvalidCredentials
	}
	hash, err := hashPassword(next)
	if err != nil {
		return err
	}
	return a.Store.UpdatePassword(ctx, id, hash)
}
func (a Accounts) DeleteOwn(ctx context.Context, id, password string) error {
	credential, err := a.Store.CredentialByID(ctx, id)
	if err != nil {
		return err
	}
	if !credential.Active || !verifyPassword(password, credential.PasswordHash) {
		return ErrInvalidCredentials
	}
	return a.Store.DeleteAnyAccount(ctx, id)
}
func (a Accounts) AdminCreateTeacher(ctx context.Context, username, password string) error {
	normalized, err := normalizeUsername(username)
	if err != nil || !validPassword(password) {
		return ErrInvalidAccountInput
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	id, err := randomID()
	if err != nil {
		return err
	}
	return a.Store.CreateTeacher(ctx, id, normalized, hash)
}
func (a Accounts) AdminResetPassword(ctx context.Context, username, password string) error {
	normalized, err := normalizeUsername(username)
	if err != nil || !validPassword(password) {
		return ErrInvalidAccountInput
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	return a.Store.ResetPassword(ctx, normalized, hash)
}
func (a Accounts) AdminDelete(ctx context.Context, username string) error {
	normalized, err := normalizeUsername(username)
	if err != nil {
		return ErrInvalidAccountInput
	}
	return a.Store.DeleteAccountByUsername(ctx, normalized)
}
