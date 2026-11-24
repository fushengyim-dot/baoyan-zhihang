package adapter

import (
	"context"
	"database/sql"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"group-platform/internal/repository"
	"testing"
)

func TestExtractionOutboxClaimAndMarkBoundary(t *testing.T) {
	for _, name := range []string{"success", "empty", "claim-commit-error", "stale-mark"} {
		t.Run(name, func(t *testing.T) {
			s, m := extractionMock(t)
			id := extractionTestDocument().ID
			m.ExpectBegin()
			q := m.ExpectQuery("SELECT task_id,generation.*FOR UPDATE SKIP LOCKED")
			if name == "empty" {
				q.WillReturnError(sql.ErrNoRows)
				m.ExpectRollback()
			} else {
				q.WillReturnRows(sqlmock.NewRows([]string{"task_id", "generation"}).AddRow(id, 3))
				m.ExpectExec("UPDATE teacher_extraction_outbox SET relay_token").WithArgs(sqlmock.AnyArg(), id, uint64(3)).WillReturnResult(sqlmock.NewResult(0, 1))
				c := m.ExpectCommit()
				if name == "claim-commit-error" {
					c.WillReturnError(errors.New("unknown"))
				}
			}
			item, ok, err := s.Next(context.Background())
			if name == "claim-commit-error" {
				if err == nil || ok {
					t.Fatal("uncertain dispatch claimed")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if name == "empty" {
				if ok {
					t.Fatal("empty claimed")
				}
				return
			}
			if !ok || item.Generation != 3 || len(item.Token) != 64 {
				t.Fatal(item)
			}
			n := int64(1)
			if name == "stale-mark" {
				n = 0
			}
			m.ExpectExec("UPDATE teacher_extraction_outbox SET dispatched_at=.*generation=.*relay_token=.*relay_until>UTC_TIMESTAMP").WithArgs(id, uint64(3), item.Token).WillReturnResult(sqlmock.NewResult(0, n))
			err = s.Mark(context.Background(), item)
			if (n == 1) != (err == nil) {
				t.Fatal(err)
			}
		})
	}
}
func TestExtractionRecoveryAtomicBoundary(t *testing.T) {
	for _, name := range []string{"retry", "exhausted", "outbox-error"} {
		t.Run(name, func(t *testing.T) {
			s, m := extractionMock(t)
			id := extractionTestDocument().ID
			n := 1
			state := "pending"
			code := ""
			if name == "exhausted" {
				n = 5
				state = "failed"
				code = "attempts_exhausted"
			}
			m.ExpectBegin()
			m.ExpectQuery("SELECT id,attempts.*LIMIT 50 FOR UPDATE SKIP LOCKED").WillReturnRows(sqlmock.NewRows([]string{"id", "attempts"}).AddRow(id, n))
			m.ExpectExec("UPDATE teacher_extraction_tasks SET state").WithArgs(state, code, id).WillReturnResult(sqlmock.NewResult(0, 1))
			if name != "exhausted" {
				e := m.ExpectExec("INSERT INTO teacher_extraction_outbox").WithArgs(id)
				if name == "outbox-error" {
					e.WillReturnError(errors.New("failed"))
				} else {
					e.WillReturnResult(sqlmock.NewResult(0, 1))
				}
			}
			if name == "outbox-error" {
				m.ExpectRollback()
			} else {
				m.ExpectCommit()
			}
			err := s.Recover(context.Background())
			if (name == "outbox-error") != (err != nil) {
				t.Fatal(err)
			}
		})
	}
}
func TestExtractionMetadataBoundary(t *testing.T) {
	for _, name := range []string{"valid", "size", "hash", "key", "title", "path", "format", "source", "text"} {
		t.Run(name, func(t *testing.T) {
			d := extractionTestDocument()
			switch name {
			case "size":
				d.SizeBytes = 0
			case "hash":
				d.SHA256 = "wrong"
			case "key":
				d.IdempotencyKey = "non ascii 中"
			case "title":
				d.Title = " "
			case "path":
				d.FileName = "../sample.docx"
			case "format":
				d.Format = "pdf"
			case "source":
				d.OfficialURL = "https://example.invalid"
			case "text":
				d.ExtractedText = "not yet extracted"
			}
			if validExtractionMetadata(d) != (name == "valid") {
				t.Fatal("metadata boundary")
			}
		})
	}
	_ = repository.ExtractionBusy
}
