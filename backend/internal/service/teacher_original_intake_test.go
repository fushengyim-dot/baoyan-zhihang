package service

import (
	"context"
	"errors"
	"testing"
)

type originalStageStub struct {
	saved bool
	err   error
}

func (s *originalStageStub) Stage(context.Context, string, []byte) error {
	if s.err == nil {
		s.saved = true
	}
	return s.err
}

type originalRefStub struct {
	calls int
	err   error
}

func (s *originalRefStub) ValidateOriginal(string, []byte) error { return nil }

func (s *originalRefStub) CommitOriginalReference(context.Context, string) error {
	s.calls++
	return s.err
}

func TestStageOriginalAndCommitKeepsOriginalOnUncertainCommit(t *testing.T) {
	files := &originalStageStub{}
	refs := &originalRefStub{err: ErrOriginalCommitUnknown}
	err := StageOriginalAndCommit(context.Background(), files, refs, "key", []byte("original"))
	if !errors.Is(err, ErrOriginalCommitUnknown) || !files.saved || refs.calls != 1 {
		t.Fatal("uncertain commit did not retain staged original")
	}
}

func TestStageOriginalAndCommitDoesNotCommitFailedStage(t *testing.T) {
	files := &originalStageStub{err: errors.New("already exists")}
	refs := &originalRefStub{}
	if StageOriginalAndCommit(context.Background(), files, refs, "key", []byte("original")) == nil || refs.calls != 0 {
		t.Fatal("commit attempted after failed staging")
	}
}
