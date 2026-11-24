package service

import (
	"context"
	"errors"
	"group-platform/internal/repository"
	"testing"
)

type relayStoreTest struct {
	item             repository.ExtractionOutboxItem
	nextErr, markErr error
	marked           int
	found            bool
}

func (s *relayStoreTest) Recover(context.Context) error { return nil }
func (s *relayStoreTest) Next(context.Context) (repository.ExtractionOutboxItem, bool, error) {
	return s.item, s.found, s.nextErr
}
func (s *relayStoreTest) Mark(context.Context, repository.ExtractionOutboxItem) error {
	s.marked++
	return s.markErr
}

type relayPublisherTest struct {
	err   error
	calls int
}

func (p *relayPublisherTest) Publish(context.Context, []byte) error { p.calls++; return p.err }
func TestExtractionRelayNormalFailureBoundary(t *testing.T) {
	for _, name := range []string{"success", "empty", "claim-error", "publish-error", "mark-error", "invalid-item"} {
		t.Run(name, func(t *testing.T) {
			s := &relayStoreTest{found: true, item: repository.ExtractionOutboxItem{TaskID: "00000000-0000-4000-8000-000000000001", Token: "lease", Generation: 1}}
			p := &relayPublisherTest{}
			switch name {
			case "empty":
				s.found = false
			case "claim-error":
				s.nextErr = errors.New("db")
			case "publish-error":
				p.err = errors.New("broker")
			case "mark-error":
				s.markErr = errors.New("commit")
			case "invalid-item":
				s.item.TaskID = "bad"
			}
			sent, err := RelayExtractionOne(context.Background(), s, p)
			if sent != (name == "success") || (err == nil) != (name == "success" || name == "empty") {
				t.Fatal(sent, err)
			}
			if name == "publish-error" && s.marked != 0 {
				t.Fatal("unconfirmed dispatch marked")
			}
			if (name == "empty" || name == "claim-error" || name == "invalid-item") && p.calls != 0 {
				t.Fatal("invalid dispatch published")
			}
		})
	}
}
