package service

import (
	"context"
	"errors"
	"group-platform/internal/repository"
)

// ErrOriginalCommitUnknown means that a commit may have succeeded.
var ErrOriginalCommitUnknown = repository.ErrOriginalCommitUnknown

type OriginalStager interface {
	Stage(context.Context, string, []byte) error
}

type OriginalReferenceWriter interface {
	ValidateOriginal(string, []byte) error
	CommitOriginalReference(context.Context, string) error
}

// StageOriginalAndCommit retains successfully staged files for every database
// outcome. A later authorized reconciliation must determine whether a reference
// exists before any cleanup; a failed commit alone is not proof of absence.
func StageOriginalAndCommit(ctx context.Context, files OriginalStager, refs OriginalReferenceWriter, key string, data []byte) error {
	if files == nil || refs == nil {
		return errors.New("original intake unavailable")
	}
	if err := refs.ValidateOriginal(key, data); err != nil {
		return err
	}
	if err := files.Stage(ctx, key, data); err != nil {
		return err
	}
	if err := refs.CommitOriginalReference(ctx, key); err != nil {
		return err
	}
	return nil
}
