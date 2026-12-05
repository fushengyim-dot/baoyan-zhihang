package repository

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")
var ErrIdempotencyConflict = errors.New("idempotency conflict")

// VolunteerPlanLockedError 表示方案处于提交后的 48 小时锁定期，Until 为解锁时刻。
type VolunteerPlanLockedError struct{ Until time.Time }

func (e VolunteerPlanLockedError) Error() string {
	return "volunteer plan locked until " + e.Until.UTC().Format(time.RFC3339)
}

type N3Store interface {
	CreateSession(context.Context, string, string) error
	RevokeSession(context.Context, string) error
	ResolveSession(context.Context, string) (string, string, error)
	SaveProfile(context.Context, string, string, string, string, []byte) (string, int, error)
	OwnProfile(context.Context, string) ([]byte, error)
	LatestProfile(context.Context, string) (string, []byte, error)
	ReportByKey(context.Context, string, string) (string, int, error)
	SaveReport(context.Context, string, string, string, string, string, []byte, []byte) (string, int, error)
	OwnReport(context.Context, string, string) ([]byte, error)
	TeacherProfiles(context.Context) ([][]byte, error)
	TeacherReport(context.Context, string) ([]byte, []byte, error)
	DeleteAccount(context.Context, string) error
}

// StudentVolunteerPlanStore persists private, versioned student plans separately
// from synthetic positioning identities.
type StudentVolunteerPlanStore interface {
	SaveVolunteerPlan(context.Context, string, string, string, string, []byte) (string, int, error)
	OwnVolunteerPlan(context.Context, string) ([]byte, error)
	TeacherVolunteerPlans(context.Context, int) ([][]byte, error)
}

// StudentVolunteerSystemStore serializes read-modify-write actions on the
// versioned plan document. The callback runs while the account row is locked.
type StudentVolunteerSystemStore interface {
	OwnVolunteerPlan(context.Context, string) ([]byte, error)
	UpdateVolunteerSystem(context.Context, string, string, string, string, func([]byte) ([]byte, error)) (string, int, error)
}

// StudentInteractionStore exposes a bounded teacher-only view of business-action metadata.
type StudentInteractionStore interface {
	TeacherInteractions(context.Context, string, int) ([][]byte, error)
	RecordInformationSearch(context.Context, string, string, string, int) error
}

// AuditEvent is one persisted audit line: who did what, to which target, with
// what result. It never carries request bodies, passwords or session tokens.
type AuditEvent struct {
	ID         string
	RequestID  string
	Actor      string
	ActorRole  string
	Action     string
	Target     string
	Result     string
	Status     int
	Skill      string
	Tokens     string
	DurationMS int64
	CreatedAt  time.Time
}

// AuditFilter narrows the teacher audit query. Empty fields mean "no filter".
type AuditFilter struct {
	Actor  string
	Result string
	Target string
}

// AuditStore persists audit lines and reads them back for the teacher console.
type AuditStore interface {
	RecordAudit(context.Context, AuditEvent) error
	TeacherAuditEvents(context.Context, AuditFilter, int) ([]AuditEvent, error)
}

// TeacherVolunteerSnapshot is a teacher-only read of one student's latest
// volunteer simulation document. It never carries credentials.
type TeacherVolunteerSnapshot struct {
	StudentID string
	Username  string
	Version   int
	UpdatedAt time.Time
	Document  []byte
}

// TeacherVolunteerOverviewStore reads the latest simulation document of each
// student for the read-only teacher dashboard.
type TeacherVolunteerOverviewStore interface {
	TeacherVolunteerSnapshots(context.Context, int) ([]TeacherVolunteerSnapshot, error)
	TeacherVolunteerSnapshot(context.Context, string) (TeacherVolunteerSnapshot, error)
}

// StudentPositioningReadStore exposes only the raw latest report to the service,
// which must project out teacher-only fields before returning it to a student.
type StudentPositioningReadStore interface {
	LatestOwnReport(context.Context, string) ([]byte, error)
}

type AccountStore interface {
	RegisterStudent(context.Context, string, string, string) error
	CreateTeacher(context.Context, string, string, string) error
	CredentialByUsername(context.Context, string) (AccountCredential, error)
	CredentialByID(context.Context, string) (AccountCredential, error)
	CreateAccountSession(context.Context, string, string, string) error
	ResolveAccountSession(context.Context, string) (string, string, error)
	RevokeAccountSession(context.Context, string) error
	RevokeAccountSessions(context.Context, string) error
	UpdatePassword(context.Context, string, string) error
	ResetPassword(context.Context, string, string) error
	DeleteAnyAccount(context.Context, string) error
	DeleteAccountByUsername(context.Context, string) error
}

type AccountCredential struct {
	ID, Username, Role, PasswordHash string
	Active                           bool
}

var ErrAccountNotFound = errors.New("account not found")
var ErrUsernameTaken = errors.New("username unavailable")
