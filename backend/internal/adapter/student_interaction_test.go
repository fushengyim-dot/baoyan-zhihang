package adapter

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"group-platform/internal/repository"
)

func TestTeacherInteractionsReadLatestForOneStudent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	query := `SELECT JSON_OBJECT('student_id',account_id,'event_type',event_type,'record_id',record_id,'version',version_no,'result_count',result_count,'created_at',created_at) FROM student_interaction_events WHERE account_id=? ORDER BY created_at DESC,id DESC LIMIT ?`
	want := `{"student_id":"student-1","event_type":"profile_saved","record_id":"profile-1","version":2,"result_count":null,"created_at":"2026-11-20 04:00:00"}`
	mock.ExpectQuery(regexp.QuoteMeta(query)).WithArgs("student-1", 100).WillReturnRows(sqlmock.NewRows([]string{"event"}).AddRow([]byte(want)))
	got, err := (N3Store{DB: db}).TeacherInteractions(context.Background(), "student-1", 100)
	if err != nil || len(got) != 1 || string(got[0]) != want {
		t.Fatalf("events=%q err=%v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRecordInformationSearchIsIdempotentAndStoresOnlyCount(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := N3Store{DB: db}
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id FROM synthetic_accounts WHERE id=? AND role='student' FOR UPDATE`)).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("student-1"))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT request_hash FROM student_interaction_events WHERE account_id=? AND idempotency_key=?`)).WithArgs("student-1", "search-1").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO student_interaction_events(id,account_id,event_type,result_count,idempotency_key,request_hash,created_at) VALUES(UUID(),?,'information_search_completed',?,?,?,UTC_TIMESTAMP(6))`)).WithArgs("student-1", 3, "search-1", "hash-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := s.RecordInformationSearch(context.Background(), "student-1", "search-1", "hash-1", 3); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRecordInformationSearchReplayAndPayloadConflict(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := N3Store{DB: db}
	lock := regexp.QuoteMeta(`SELECT id FROM synthetic_accounts WHERE id=? AND role='student' FOR UPDATE`)
	prior := regexp.QuoteMeta(`SELECT request_hash FROM student_interaction_events WHERE account_id=? AND idempotency_key=?`)
	for i := 0; i < 2; i++ {
		mock.ExpectBegin()
		mock.ExpectQuery(lock).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("student-1"))
		mock.ExpectQuery(prior).WithArgs("student-1", "search-1").WillReturnRows(sqlmock.NewRows([]string{"request_hash"}).AddRow("hash-1"))
		mock.ExpectCommit()
		if err := s.RecordInformationSearch(context.Background(), "student-1", "search-1", "hash-1", 3); err != nil {
			t.Fatalf("same-payload replay: %v", err)
		}
	}
	mock.ExpectBegin()
	mock.ExpectQuery(lock).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("student-1"))
	mock.ExpectQuery(prior).WithArgs("student-1", "search-1").WillReturnRows(sqlmock.NewRows([]string{"request_hash"}).AddRow("hash-1"))
	mock.ExpectRollback()
	if err := s.RecordInformationSearch(context.Background(), "student-1", "search-1", "hash-2", 4); !errors.Is(err, repository.ErrIdempotencyConflict) {
		t.Fatalf("changed-payload replay error=%v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestTeacherInteractionsRejectUnboundedRead(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := (N3Store{DB: db}).TeacherInteractions(context.Background(), "", 101); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("error=%v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestVolunteerPlanInteractionFailureRollsBackPlan(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`)).WithArgs("student-1", "key-1").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id FROM synthetic_accounts WHERE id=? AND role='student' FOR UPDATE`)).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("student-1"))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`)).WithArgs("student-1", "key-1").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id,created_at FROM student_volunteer_plans WHERE account_id=? ORDER BY version_no DESC LIMIT 1`)).WithArgs("student-1").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COALESCE(MAX(version_no),0)+1 FROM student_volunteer_plans WHERE account_id=?`)).WithArgs("student-1").WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow(1))
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO student_volunteer_plans(id,account_id,version_no,plan_json,idempotency_key,request_hash,created_at) VALUES(?,?,?,?,?,?,UTC_TIMESTAMP(6))`)).WithArgs("plan-1", "student-1", 1, []byte(`{"title":"plan"}`), "key-1", "hash-1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO student_interaction_events(id,account_id,event_type,record_id,version_no,created_at) VALUES(UUID(),?,'volunteer_plan_saved',?,?,UTC_TIMESTAMP(6))`)).WithArgs("student-1", "plan-1", 1).WillReturnError(errors.New("event write failed"))
	mock.ExpectRollback()
	if _, _, err := (N3Store{DB: db}).SaveVolunteerPlan(context.Background(), "student-1", "key-1", "hash-1", "plan-1", []byte(`{"title":"plan"}`)); err == nil {
		t.Fatal("plan write succeeded after its required interaction event failed")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
