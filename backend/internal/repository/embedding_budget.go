package repository

import (
	"context"
	"errors"
)

var ErrEmbeddingBudgetExceeded = errors.New("embedding daily budget exceeded")
var ErrEmbeddingReservationConflict = errors.New("embedding reservation conflict")

// EmbeddingUsageBudget contains only opaque reservation IDs and token counts.
// It must not persist input text, user identifiers, or prompts.
type EmbeddingUsageBudget interface {
	ReserveEmbeddingUsage(context.Context, string, int, int) error
	CommitEmbeddingUsage(context.Context, string, int) error
	ReleaseEmbeddingUsage(context.Context, string) error
}
