package repository

import (
	"context"
	"time"
)

type ExtractionClaimState uint8

const (
	ExtractionBusy ExtractionClaimState = iota
	ExtractionClaimed
	ExtractionTerminal
)

type ExtractionLease struct {
	Document  TeacherOriginalReference
	Token     string
	ExpiresAt time.Time
}

// Implementations must serialize claims and fence every write by ID and token.
// Complete rechecks teacher authorization and atomically inserts a pending-review
// document with the succeeded task state. Fail atomically records a terminal
// failure or bounded delayed retry plus outbox intent. Unknown commits are errors.
type ExtractionWorkerStore interface {
	Claim(context.Context, string) (ExtractionLease, ExtractionClaimState, error)
	ActiveTeacher(context.Context, string) (bool, error)
	Complete(context.Context, ExtractionLease, ExtractedDocument) error
	Fail(context.Context, ExtractionLease, string, bool) error
}

type ExtractionOriginalReader interface {
	// Read must enforce the provided byte limit before allocating/returning data.
	Read(context.Context, string, int64) ([]byte, error)
}
