package adapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"group-platform/internal/repository"
	"testing"
)

func TestExtractionTaskQueriesOwnershipBoundary(t *testing.T) {
	for _, name := range []string{"owner", "missing", "other-metadata", "query-error", "find", "find-empty", "cross-mode"} {
		t.Run(name, func(t *testing.T) {
			s, m := extractionMock(t)
			d := extractionTestDocument()
			raw, _ := json.Marshal(d)
			if name == "find" || name == "find-empty" || name == "cross-mode" {
				q := m.ExpectQuery("SELECT metadata,state,attempts,failure_code FROM teacher_extraction_tasks WHERE teacher_id=\\? AND idempotency_key=\\?").WithArgs(d.TeacherID, d.IdempotencyKey)
				if name == "find" {
					q.WillReturnRows(sqlmock.NewRows([]string{"metadata", "state", "attempts", "failure"}).AddRow(raw, "pending", 0, ""))
				} else {
					q.WillReturnError(sql.ErrNoRows)
					m.ExpectQuery("SELECT EXISTS.*teacher_source_documents").WithArgs(d.TeacherID, d.IdempotencyKey).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(name == "cross-mode"))
				}
				task, ok, err := s.FindTask(context.Background(), d.TeacherID, d.IdempotencyKey)
				if name == "cross-mode" {
					if !errors.Is(err, repository.ErrTeacherUploadConflict) {
						t.Fatal(err)
					}
				} else if err != nil || ok != (name == "find") || ok && task.Document.ID != d.ID {
					t.Fatal(ok, err)
				}
				return
			}
			q := m.ExpectQuery("SELECT metadata,state,attempts,failure_code FROM teacher_extraction_tasks WHERE id=\\? AND teacher_id=\\?").WithArgs(d.ID, d.TeacherID)
			switch name {
			case "missing":
				q.WillReturnError(sql.ErrNoRows)
			case "query-error":
				q.WillReturnError(errors.New("private query"))
			default:
				if name == "other-metadata" {
					d.TeacherID = "other"
					raw, _ = json.Marshal(d)
				}
				q.WillReturnRows(sqlmock.NewRows([]string{"metadata", "state", "attempts", "failure"}).AddRow(raw, "pending", 0, ""))
			}
			_, err := s.Task(context.Background(), extractionTestDocument().TeacherID, d.ID)
			if (name == "owner") != (err == nil) {
				t.Fatal(err)
			}
			if name == "missing" && !errors.Is(err, repository.ErrTeacherUploadNotFound) {
				t.Fatal(err)
			}
		})
	}
}
func TestSynchronousUploadReservesTeacherKey(t *testing.T) {
	for _, name := range []string{"success", "revoked", "async-conflict", "unknown-commit"} {
		t.Run(name, func(t *testing.T) {
			s, m := extractionMock(t)
			d := extractionTestDocument()
			m.ExpectBegin()
			m.ExpectQuery("SELECT active.*FOR UPDATE").WithArgs(d.TeacherID).WillReturnRows(sqlmock.NewRows([]string{"active"}).AddRow(name != "revoked"))
			if name == "revoked" {
				m.ExpectRollback()
			} else {
				m.ExpectQuery("SELECT EXISTS.*teacher_extraction_tasks").WithArgs(d.TeacherID, d.IdempotencyKey).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(name == "async-conflict"))
				if name == "async-conflict" {
					m.ExpectRollback()
				} else {
					m.ExpectExec("INSERT INTO teacher_source_documents").WillReturnResult(sqlmock.NewResult(1, 1))
					c := m.ExpectCommit()
					if name == "unknown-commit" {
						c.WillReturnError(errors.New("lost commit"))
					}
				}
			}
			err := (TeacherUploadStore{DB: s.DB}).Save(context.Background(), d)
			if (name == "success") != (err == nil) {
				t.Fatal(err)
			}
			if name == "async-conflict" && !errors.Is(err, repository.ErrTeacherUploadConflict) {
				t.Fatal(err)
			}
			if name == "unknown-commit" && !errors.Is(err, repository.ErrOriginalCommitUnknown) {
				t.Fatal(err)
			}
		})
	}
}
func TestAsyncEnqueueRejectsSynchronousKey(t *testing.T) {
	s, m := extractionMock(t)
	d := extractionTestDocument()
	m.ExpectBegin()
	m.ExpectQuery("SELECT active.*FOR UPDATE").WithArgs(d.TeacherID).WillReturnRows(sqlmock.NewRows([]string{"active"}).AddRow(true))
	m.ExpectQuery("SELECT id,request_hash FROM teacher_source_documents").WithArgs(d.TeacherID, d.IdempotencyKey).WillReturnRows(sqlmock.NewRows([]string{"id", "hash"}).AddRow(d.ID, d.RequestHash))
	m.ExpectRollback()
	if _, err := s.Enqueue(context.Background(), d); !errors.Is(err, repository.ErrTeacherUploadConflict) {
		t.Fatal(err)
	}
}
func TestSynchronousLookupRejectsAsyncKey(t *testing.T) {
	s, m := extractionMock(t)
	d := extractionTestDocument()
	m.ExpectQuery("SELECT EXISTS.*teacher_extraction_tasks").WithArgs(d.TeacherID, d.IdempotencyKey).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	_, _, err := (TeacherUploadStore{DB: s.DB}).Find(context.Background(), d.TeacherID, d.IdempotencyKey)
	if !errors.Is(err, repository.ErrTeacherUploadConflict) {
		t.Fatal(err)
	}
}
