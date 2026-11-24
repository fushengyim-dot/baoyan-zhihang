package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"group-platform/internal/repository"
	"strings"
	"testing"
	"time"
)

// Control-flow doubles only: these tests do not execute or claim OCR recognition.
type workerStoreTest struct {
	lease                                     repository.ExtractionLease
	state                                     repository.ExtractionClaimState
	active                                    bool
	claimErr, activeErr, completeErr, failErr error
	claims, completed, failures               int
	code                                      string
	retry                                     bool
}

func (s *workerStoreTest) Claim(context.Context, string) (repository.ExtractionLease, repository.ExtractionClaimState, error) {
	s.claims++
	return s.lease, s.state, s.claimErr
}
func (s *workerStoreTest) ActiveTeacher(context.Context, string) (bool, error) {
	return s.active, s.activeErr
}
func (s *workerStoreTest) Complete(context.Context, repository.ExtractionLease, repository.ExtractedDocument) error {
	s.completed++
	return s.completeErr
}
func (s *workerStoreTest) Fail(_ context.Context, _ repository.ExtractionLease, code string, retry bool) error {
	s.failures++
	s.code = code
	s.retry = retry
	return s.failErr
}

type workerReaderTest struct {
	data  []byte
	calls int
	err   error
}

func (r *workerReaderTest) Read(context.Context, string, int64) ([]byte, error) {
	r.calls++
	return r.data, r.err
}

type workerExtractorTest struct {
	result repository.ExtractedDocument
	calls  int
	err    error
	after  func()
}

func (e *workerExtractorTest) ExtractDocument(context.Context, string, []byte) (repository.ExtractedDocument, error) {
	e.calls++
	if e.after != nil {
		e.after()
	}
	return e.result, e.err
}

func TestExtractionWorkerNormalFailureBoundary(t *testing.T) {
	for _, name := range []string{"success", "terminal", "busy", "claim-error", "revoked", "auth-error", "tampered", "read-error", "invalid-input", "temporary-error", "invalid-output", "commit-unknown", "failure-commit-unknown", "expired", "expires-during-work", "wrong-id", "malformed", "unknown-field", "oversized", "cancelled", "empty-token", "invalid-metadata", "trailing-json", "bad-format", "invalid-utf8"} {
		t.Run(name, func(t *testing.T) {
			now := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)
			id := "00000000-0000-4000-8000-000000000001"
			data := []byte("synthetic control-flow bytes")
			hash := sha256.Sum256(data)
			store := &workerStoreTest{state: repository.ExtractionClaimed, active: true, lease: repository.ExtractionLease{Token: "synthetic-lease", ExpiresAt: now.Add(time.Minute), Document: repository.TeacherOriginalReference{ID: id, TeacherID: "synthetic-teacher", FileName: "synthetic.docx", Format: "docx", SizeBytes: int64(len(data)), SHA256: hex.EncodeToString(hash[:])}}}
			reader := &workerReaderTest{data: data}
			extractor := &workerExtractorTest{result: repository.ExtractedDocument{Format: "docx", PageCount: 1, Text: "synthetic worker result"}}
			worker := ExtractionWorker{Store: store, Originals: reader, Extractor: extractor, Now: func() time.Time { return now }}
			body := []byte(`{"version":1,"task_id":"` + id + `"}`)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			expected := ExtractionAcknowledge
			wantComplete := 1
			wantExtract := 1
			wantFail := 0
			wantRetry := false
			switch name {
			case "terminal":
				store.state = repository.ExtractionTerminal
				wantComplete = 0
				wantExtract = 0
			case "busy":
				store.state = repository.ExtractionBusy
				expected = ExtractionDeferred
				wantComplete = 0
				wantExtract = 0
			case "claim-error":
				store.claimErr = errors.New("private db detail")
				expected = ExtractionDeferred
				wantComplete = 0
				wantExtract = 0
			case "revoked":
				store.active = false
				wantComplete = 0
				wantExtract = 0
				wantFail = 1
			case "auth-error":
				store.activeErr = errors.New("private auth detail")
				expected = ExtractionDeferred
				wantComplete = 0
				wantExtract = 0
			case "tampered":
				reader.data = []byte("modified")
				wantComplete = 0
				wantExtract = 0
				wantFail = 1
			case "read-error":
				reader.err = errors.New("private path")
				wantComplete = 0
				wantExtract = 0
				wantFail = 1
				wantRetry = true
			case "invalid-input":
				extractor.err = repository.ErrDocumentInvalid
				wantComplete = 0
				wantFail = 1
			case "temporary-error":
				extractor.err = errors.New("private extraction detail")
				wantComplete = 0
				wantFail = 1
				wantRetry = true
			case "invalid-output":
				extractor.result.Text = ""
				wantComplete = 0
				wantFail = 1
			case "commit-unknown":
				store.completeErr = repository.ErrOriginalCommitUnknown
				expected = ExtractionDeferred
			case "failure-commit-unknown":
				reader.data = nil
				store.failErr = errors.New("unknown commit")
				expected = ExtractionDeferred
				wantComplete = 0
				wantExtract = 0
				wantFail = 1
			case "expired":
				store.lease.ExpiresAt = now
				expected = ExtractionDeferred
				wantComplete = 0
				wantExtract = 0
			case "expires-during-work":
				extractor.after = func() { now = now.Add(2 * time.Minute) }
				expected = ExtractionDeferred
				wantComplete = 0
			case "wrong-id":
				store.lease.Document.ID = "other"
				expected = ExtractionDeferred
				wantComplete = 0
				wantExtract = 0
			case "malformed":
				body = []byte(`{"version":1}`)
				expected = ExtractionReject
				wantComplete = 0
				wantExtract = 0
			case "unknown-field":
				body = []byte(`{"version":1,"task_id":"` + id + `","text":"forbidden"}`)
				expected = ExtractionReject
				wantComplete = 0
				wantExtract = 0
			case "oversized":
				body = []byte(strings.Repeat(" ", 257))
				expected = ExtractionReject
				wantComplete = 0
				wantExtract = 0
			case "empty-token":
				store.lease.Token = ""
				expected = ExtractionDeferred
				wantComplete = 0
				wantExtract = 0
			case "invalid-metadata":
				store.lease.Document.SizeBytes = 0
				wantComplete = 0
				wantExtract = 0
				wantFail = 1
			case "trailing-json":
				body = append(body, []byte(` {}`)...)
				expected = ExtractionReject
				wantComplete = 0
				wantExtract = 0
			case "bad-format":
				extractor.result.Format = "png"
				wantComplete = 0
				wantFail = 1
			case "invalid-utf8":
				body = []byte{255}
				expected = ExtractionReject
				wantComplete = 0
				wantExtract = 0
			case "cancelled":
				cancel()
				expected = ExtractionDeferred
				wantComplete = 0
				wantExtract = 0
			}
			got, err := worker.Handle(ctx, body)
			if got != expected || store.completed != wantComplete || extractor.calls != wantExtract || store.failures != wantFail || store.retry != wantRetry {
				t.Fatalf("decision=%v complete=%d extract=%d fail=%d retry=%v", got, store.completed, extractor.calls, store.failures, store.retry)
			}
			if err != nil && err.Error() != ErrExtractionWorkerUnavailable.Error() {
				t.Fatalf("private error leaked: %v", err)
			}
			if expected == ExtractionReject && store.claims != 0 {
				t.Fatal("invalid message reached store")
			}
			if name == "tampered" && store.code != "original_integrity" {
				t.Fatal("missing integrity failure")
			}
			if name == "revoked" && reader.calls != 0 {
				t.Fatal("revoked actor read original")
			}
		})
	}
}
