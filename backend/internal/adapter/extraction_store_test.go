package adapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"group-platform/internal/repository"
	"strings"
	"testing"
	"time"
)

func extractionTestDocument() repository.TeacherOriginalReference {
	return repository.TeacherOriginalReference{ID: "00000000-0000-4000-8000-000000000011", TeacherID: "synthetic-teacher", Title: "Synthetic", FileName: "sample.docx", Format: "docx", SizeBytes: 3, SHA256: strings.Repeat("a", 64), RequestHash: strings.Repeat("b", 64), IdempotencyKey: "synthetic-key", SubmittedAt: time.Now().UTC()}
}
func extractionMock(t *testing.T) (ExtractionStore, sqlmock.Sqlmock) {
	t.Helper()
	db, m, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := m.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		db.Close()
	})
	return ExtractionStore{DB: db}, m
}

// SQL mocks validate calls and transaction failure handling, not MySQL locking semantics.
func TestExtractionClaimNormalFailureBoundary(t *testing.T) {
	for _, name := range []string{"success", "busy", "terminal", "missing", "exhausted", "commit-unknown"} {
		t.Run(name, func(t *testing.T) {
			s, m := extractionMock(t)
			d := extractionTestDocument()
			raw, _ := json.Marshal(d)
			m.ExpectBegin()
			q := m.ExpectQuery("SELECT state,attempts").WithArgs(d.ID)
			state := "pending"
			attempts := 0
			ready := true
			switch name {
			case "busy":
				state = "processing"
				ready = false
			case "terminal":
				state = "succeeded"
			case "exhausted":
				attempts = 5
			}
			if name == "missing" {
				q.WillReturnError(sql.ErrNoRows)
			} else {
				q.WillReturnRows(sqlmock.NewRows([]string{"state", "attempts", "ready", "metadata"}).AddRow(state, attempts, ready, raw))
			}
			if name == "busy" || name == "terminal" || name == "missing" {
				m.ExpectRollback()
			} else if name == "exhausted" {
				m.ExpectExec("UPDATE teacher_extraction_tasks SET state='failed'").WithArgs(d.ID).WillReturnResult(sqlmock.NewResult(0, 1))
				m.ExpectCommit()
			} else {
				m.ExpectExec("UPDATE teacher_extraction_tasks SET state='processing'").WithArgs(sqlmock.AnyArg(), d.ID).WillReturnResult(sqlmock.NewResult(0, 1))
				m.ExpectQuery("SELECT CAST").WithArgs(d.ID).WillReturnRows(sqlmock.NewRows([]string{"expiry"}).AddRow(time.Now().Add(time.Minute).UnixMicro()))
				c := m.ExpectCommit()
				if name == "commit-unknown" {
					c.WillReturnError(errors.New("private db detail"))
				}
			}
			lease, stateGot, err := s.Claim(context.Background(), d.ID)
			if name == "commit-unknown" {
				if !errors.Is(err, repository.ErrOriginalCommitUnknown) || stateGot == repository.ExtractionClaimed {
					t.Fatal("unknown commit accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := repository.ExtractionClaimed
			if name == "busy" {
				want = repository.ExtractionBusy
			}
			if name == "terminal" || name == "missing" || name == "exhausted" {
				want = repository.ExtractionTerminal
			}
			if stateGot != want {
				t.Fatal(stateGot)
			}
			if want == repository.ExtractionClaimed && (len(lease.Token) != 64 || lease.Document.ID != d.ID) {
				t.Fatal("invalid lease")
			}
		})
	}
}
func TestExtractionCompleteNormalFailureBoundary(t *testing.T) {
	for _, name := range []string{"success", "stale", "revoked", "insert-error", "expired-at-update", "commit-unknown"} {
		t.Run(name, func(t *testing.T) {
			s, m := extractionMock(t)
			d := extractionTestDocument()
			raw, _ := json.Marshal(d)
			l := repository.ExtractionLease{Document: d, Token: "lease"}
			m.ExpectBegin()
			q := m.ExpectQuery("SELECT metadata,attempts.*lease_token=.*lease_until>UTC_TIMESTAMP.*FOR UPDATE").WithArgs(d.ID, l.Token)
			if name == "stale" {
				q.WillReturnError(sql.ErrNoRows)
				m.ExpectRollback()
			} else {
				q.WillReturnRows(sqlmock.NewRows([]string{"metadata", "attempts"}).AddRow(raw, 1))
				m.ExpectQuery("SELECT active.*FOR UPDATE").WithArgs(d.TeacherID).WillReturnRows(sqlmock.NewRows([]string{"active"}).AddRow(name != "revoked"))
				if name == "revoked" {
					m.ExpectRollback()
				} else {
					e := m.ExpectExec("INSERT INTO teacher_source_documents")
					if name == "insert-error" {
						e.WillReturnError(errors.New("insert failure"))
						m.ExpectRollback()
					} else {
						e.WillReturnResult(sqlmock.NewResult(1, 1))
						n := int64(1)
						if name == "expired-at-update" {
							n = 0
						}
						m.ExpectExec("UPDATE teacher_extraction_tasks SET state='succeeded'.*lease_token=.*lease_until>UTC_TIMESTAMP").WithArgs(d.ID, l.Token).WillReturnResult(sqlmock.NewResult(0, n))
						if n == 0 {
							m.ExpectRollback()
						} else {
							c := m.ExpectCommit()
							if name == "commit-unknown" {
								c.WillReturnError(errors.New("commit lost"))
							}
						}
					}
				}
			}
			err := s.Complete(context.Background(), l, repository.ExtractedDocument{Format: "docx", PageCount: 1, Text: "synthetic"})
			if (name == "success") != (err == nil) {
				t.Fatalf("unexpected result %v", err)
			}
			if name == "commit-unknown" && !errors.Is(err, repository.ErrOriginalCommitUnknown) {
				t.Fatal("unknown commit lost")
			}
		})
	}
}
func TestExtractionFailureRetryBoundary(t *testing.T) {
	for _, name := range []string{"retry", "permanent", "exhausted", "outbox-error", "commit-unknown"} {
		t.Run(name, func(t *testing.T) {
			s, m := extractionMock(t)
			d := extractionTestDocument()
			raw, _ := json.Marshal(d)
			attempts := 1
			if name == "exhausted" {
				attempts = 5
			}
			l := repository.ExtractionLease{Document: d, Token: "lease"}
			m.ExpectBegin()
			m.ExpectQuery("SELECT metadata,attempts").WithArgs(d.ID, l.Token).WillReturnRows(sqlmock.NewRows([]string{"metadata", "attempts"}).AddRow(raw, attempts))
			state := "pending"
			if name == "permanent" || name == "exhausted" {
				state = "failed"
			}
			m.ExpectExec("UPDATE teacher_extraction_tasks SET state=\\?").WithArgs(state, "extraction_failed", d.ID, l.Token).WillReturnResult(sqlmock.NewResult(0, 1))
			if state == "pending" {
				e := m.ExpectExec("INSERT INTO teacher_extraction_outbox").WithArgs(d.ID)
				if name == "outbox-error" {
					e.WillReturnError(errors.New("outbox failed"))
				} else {
					e.WillReturnResult(sqlmock.NewResult(1, 1))
				}
			}
			if name == "outbox-error" {
				m.ExpectRollback()
			} else {
				c := m.ExpectCommit()
				if name == "commit-unknown" {
					c.WillReturnError(errors.New("commit failed"))
				}
			}
			err := s.Fail(context.Background(), l, "extraction_failed", name != "permanent")
			if (name == "outbox-error" || name == "commit-unknown") != (err != nil) {
				t.Fatal(err)
			}
		})
	}
}
func TestExtractionEnqueueAtomicFailureBoundary(t *testing.T) {
	for _, name := range []string{"success", "duplicate", "conflict", "outbox-error", "commit-unknown", "revoked"} {
		t.Run(name, func(t *testing.T) {
			s, m := extractionMock(t)
			d := extractionTestDocument()
			m.ExpectBegin()
			m.ExpectQuery("SELECT active.*FOR UPDATE").WithArgs(d.TeacherID).WillReturnRows(sqlmock.NewRows([]string{"active"}).AddRow(name != "revoked"))
			if name == "revoked" {
				m.ExpectRollback()
			} else {
				m.ExpectQuery("SELECT id,request_hash FROM teacher_source_documents").WithArgs(d.TeacherID, d.IdempotencyKey).WillReturnError(sql.ErrNoRows)
				q := m.ExpectQuery("SELECT id,request_hash FROM teacher_extraction_tasks").WithArgs(d.TeacherID, d.IdempotencyKey)
				if name == "duplicate" || name == "conflict" {
					hash := d.RequestHash
					if name == "conflict" {
						hash = "different"
					}
					q.WillReturnRows(sqlmock.NewRows([]string{"id", "request_hash"}).AddRow(d.ID, hash))
					m.ExpectRollback()
				} else {
					q.WillReturnError(sql.ErrNoRows)
					m.ExpectExec("INSERT INTO teacher_extraction_tasks").WithArgs(d.ID, d.TeacherID, d.IdempotencyKey, d.RequestHash, sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
					e := m.ExpectExec("INSERT INTO teacher_extraction_outbox").WithArgs(d.ID)
					if name == "outbox-error" {
						e.WillReturnError(errors.New("outbox fail"))
						m.ExpectRollback()
					} else {
						e.WillReturnResult(sqlmock.NewResult(1, 1))
						c := m.ExpectCommit()
						if name == "commit-unknown" {
							c.WillReturnError(errors.New("lost commit"))
						}
					}
				}
			}
			id, err := s.Enqueue(context.Background(), d)
			good := name == "success" || name == "duplicate"
			if good != (err == nil) || good && id != d.ID {
				t.Fatalf("id=%s err=%v", id, err)
			}
		})
	}
}
