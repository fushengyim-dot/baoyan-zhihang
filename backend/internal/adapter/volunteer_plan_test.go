package adapter

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"group-platform/internal/repository"
)

func TestVolunteerPlanSaveCreatesVersionUnderAccountLock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := N3Store{DB: db}
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`)).WithArgs("student-1", "key-1").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id FROM synthetic_accounts WHERE id=? AND role='student' FOR UPDATE`)).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("student-1"))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`)).WithArgs("student-1", "key-1").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,created_at FROM student_volunteer_plans WHERE account_id=? ORDER BY version_no DESC LIMIT 1`)).WithArgs("student-1").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COALESCE(MAX(version_no),0)+1 FROM student_volunteer_plans WHERE account_id=?`)).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow(1))
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO student_volunteer_plans(id,account_id,version_no,plan_json,idempotency_key,request_hash,created_at) VALUES(?,?,?,?,?,?,UTC_TIMESTAMP(6))`)).WithArgs("plan-1", "student-1", 1, []byte(`{"title":"plan"}`), "key-1", "hash-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO student_interaction_events(id,account_id,event_type,record_id,version_no,created_at) VALUES(UUID(),?,'volunteer_plan_saved',?,?,UTC_TIMESTAMP(6))`)).WithArgs("student-1", "plan-1", 1).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	id, version, err := s.SaveVolunteerPlan(context.Background(), "student-1", "key-1", "hash-1", "plan-1", []byte(`{"title":"plan"}`))
	if err != nil || id != "plan-1" || version != 1 {
		t.Fatalf("id=%q version=%d err=%v", id, version, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestVolunteerPlanSaveReplaysOrRejectsChangedPayload(t *testing.T) {
	for _, tc := range []struct {
		name, storedHash, requestHash string
		wantErr                       error
	}{
		{name: "replay", storedHash: "hash-1", requestHash: "hash-1"},
		{name: "changed payload", storedHash: "hash-1", requestHash: "hash-2", wantErr: repository.ErrIdempotencyConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			mock.ExpectBegin()
			mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`)).WithArgs("student-1", "key-1").WillReturnRows(sqlmock.NewRows([]string{"id", "request_hash", "version_no"}).AddRow("prior-id", tc.storedHash, 3))
			if tc.wantErr == nil {
				mock.ExpectCommit()
			} else {
				mock.ExpectRollback()
			}
			id, version, gotErr := (N3Store{DB: db}).SaveVolunteerPlan(context.Background(), "student-1", "key-1", tc.requestHash, "new-id", []byte(`{}`))
			if !errors.Is(gotErr, tc.wantErr) {
				t.Fatalf("error=%v want=%v", gotErr, tc.wantErr)
			}
			if tc.wantErr == nil && (id != "prior-id" || version != 3) {
				t.Fatalf("replay id=%q version=%d", id, version)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestVolunteerPlanReadReturnsLatestOwnedPayload(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	body := []byte(`{"title":"plan","choices":[]}`)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT plan_json FROM student_volunteer_plans WHERE account_id=? ORDER BY version_no DESC LIMIT 1`)).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"plan_json"}).AddRow(body))
	got, err := (N3Store{DB: db}).OwnVolunteerPlan(context.Background(), "student-1")
	if err != nil || string(got) != string(body) {
		t.Fatalf("body=%s err=%v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestVolunteerPlanSaveRejectsChangeInside48hLock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`)).WithArgs("student-1", "key-2").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id FROM synthetic_accounts WHERE id=? AND role='student' FOR UPDATE`)).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("student-1"))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`)).WithArgs("student-1", "key-2").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,created_at FROM student_volunteer_plans WHERE account_id=? ORDER BY version_no DESC LIMIT 1`)).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow("plan-1", time.Now().UTC()))
	mock.ExpectRollback()
	_, _, err = (N3Store{DB: db}).SaveVolunteerPlan(context.Background(), "student-1", "key-2", "hash-2", "plan-2", []byte(`{"title":"plan2"}`))
	var locked repository.VolunteerPlanLockedError
	if !errors.As(err, &locked) {
		t.Fatalf("expected lock error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
