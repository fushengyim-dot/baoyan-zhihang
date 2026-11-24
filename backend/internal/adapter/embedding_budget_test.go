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

func TestReserveEmbeddingUsageEnforcesSharedDailyLimit(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := EmbeddingBudgetStore{DB: db}
	reserveSQL := `INSERT INTO embedding_usage_reservations(request_id,usage_day,reserved_tokens,status,expires_at) VALUES(?,UTC_DATE(),?,'reserved',UTC_TIMESTAMP(6)+INTERVAL 10 MINUTE)`
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`INSERT IGNORE INTO embedding_daily_usage(usage_day,committed_tokens,reserved_tokens) VALUES(UTC_DATE(),0,0)`)).WillReturnResult(sqlmock.NewResult(0, 1))
	usageQuery := regexp.QuoteMeta(`SELECT committed_tokens,reserved_tokens FROM embedding_daily_usage WHERE usage_day=? FOR UPDATE`)
	firstUsageQuery := regexp.QuoteMeta(`SELECT DATE_FORMAT(usage_day,'%Y-%m-%d'),committed_tokens,reserved_tokens FROM embedding_daily_usage WHERE usage_day=UTC_DATE() FOR UPDATE`)
	mock.ExpectQuery(firstUsageQuery).WillReturnRows(sqlmock.NewRows([]string{"usage_day", "committed_tokens", "reserved_tokens"}).AddRow("2026-11-22", 7, 2))
	expiredQuery := regexp.QuoteMeta(`SELECT request_id,reserved_tokens FROM embedding_usage_reservations WHERE usage_day=? AND status='reserved' AND expires_at<UTC_TIMESTAMP(6) FOR UPDATE`)
	mock.ExpectQuery(expiredQuery).WithArgs("2026-11-22").WillReturnRows(sqlmock.NewRows([]string{"request_id", "reserved_tokens"}))
	mock.ExpectQuery(usageQuery).WithArgs("2026-11-22").WillReturnRows(sqlmock.NewRows([]string{"committed_tokens", "reserved_tokens"}).AddRow(7, 2))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT request_id FROM embedding_usage_reservations WHERE request_id=?`)).WithArgs("12345678-1234-4234-8234-123456789abc").WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(regexp.QuoteMeta(reserveSQL)).WithArgs("12345678-1234-4234-8234-123456789abc", 3).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE embedding_daily_usage SET reserved_tokens=reserved_tokens+? WHERE usage_day=?`)).WithArgs(3, "2026-11-22").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := store.ReserveEmbeddingUsage(context.Background(), "12345678-1234-4234-8234-123456789abc", 3, 12); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestReserveEmbeddingUsageRejectsOverBudgetWithoutInsert(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := EmbeddingBudgetStore{DB: db}
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`INSERT IGNORE INTO embedding_daily_usage(usage_day,committed_tokens,reserved_tokens) VALUES(UTC_DATE(),0,0)`)).WillReturnResult(sqlmock.NewResult(0, 0))
	usageQuery := regexp.QuoteMeta(`SELECT committed_tokens,reserved_tokens FROM embedding_daily_usage WHERE usage_day=? FOR UPDATE`)
	firstUsageQuery := regexp.QuoteMeta(`SELECT DATE_FORMAT(usage_day,'%Y-%m-%d'),committed_tokens,reserved_tokens FROM embedding_daily_usage WHERE usage_day=UTC_DATE() FOR UPDATE`)
	mock.ExpectQuery(firstUsageQuery).WillReturnRows(sqlmock.NewRows([]string{"usage_day", "committed_tokens", "reserved_tokens"}).AddRow("2026-11-22", 9, 0))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT request_id,reserved_tokens FROM embedding_usage_reservations WHERE usage_day=? AND status='reserved' AND expires_at<UTC_TIMESTAMP(6) FOR UPDATE`)).WithArgs("2026-11-22").WillReturnRows(sqlmock.NewRows([]string{"request_id", "reserved_tokens"}))
	mock.ExpectQuery(usageQuery).WithArgs("2026-11-22").WillReturnRows(sqlmock.NewRows([]string{"committed_tokens", "reserved_tokens"}).AddRow(9, 0))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT request_id FROM embedding_usage_reservations WHERE request_id=?`)).WithArgs("12345678-1234-4234-8234-123456789abc").WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()
	err = store.ReserveEmbeddingUsage(context.Background(), "12345678-1234-4234-8234-123456789abc", 2, 10)
	if !errors.Is(err, repository.ErrEmbeddingBudgetExceeded) {
		t.Fatalf("expected budget error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestReserveEmbeddingUsageReclaimsExpiredReservation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := EmbeddingBudgetStore{DB: db}
	day := "2026-11-22"
	newID := "12345678-1234-4234-8234-123456789abc"
	oldID := "87654321-4321-4321-8321-cba987654321"
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`INSERT IGNORE INTO embedding_daily_usage(usage_day,committed_tokens,reserved_tokens) VALUES(UTC_DATE(),0,0)`)).WillReturnResult(sqlmock.NewResult(0, 0))
	firstUsageQuery := regexp.QuoteMeta(`SELECT DATE_FORMAT(usage_day,'%Y-%m-%d'),committed_tokens,reserved_tokens FROM embedding_daily_usage WHERE usage_day=UTC_DATE() FOR UPDATE`)
	mock.ExpectQuery(firstUsageQuery).WillReturnRows(sqlmock.NewRows([]string{"usage_day", "committed_tokens", "reserved_tokens"}).AddRow(day, 4, 5))
	expiredQuery := regexp.QuoteMeta(`SELECT request_id,reserved_tokens FROM embedding_usage_reservations WHERE usage_day=? AND status='reserved' AND expires_at<UTC_TIMESTAMP(6) FOR UPDATE`)
	mock.ExpectQuery(expiredQuery).WithArgs(day).WillReturnRows(sqlmock.NewRows([]string{"request_id", "reserved_tokens"}).AddRow(oldID, 5))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE embedding_usage_reservations SET status='released' WHERE request_id=? AND status='reserved'`)).WithArgs(oldID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE embedding_daily_usage SET reserved_tokens=reserved_tokens-? WHERE usage_day=? AND reserved_tokens>=?`)).WithArgs(5, day, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	usageQuery := regexp.QuoteMeta(`SELECT committed_tokens,reserved_tokens FROM embedding_daily_usage WHERE usage_day=? FOR UPDATE`)
	mock.ExpectQuery(usageQuery).WithArgs(day).WillReturnRows(sqlmock.NewRows([]string{"committed_tokens", "reserved_tokens"}).AddRow(4, 0))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT request_id FROM embedding_usage_reservations WHERE request_id=?`)).WithArgs(newID).WillReturnError(sql.ErrNoRows)
	reserveSQL := `INSERT INTO embedding_usage_reservations(request_id,usage_day,reserved_tokens,status,expires_at) VALUES(?,UTC_DATE(),?,'reserved',UTC_TIMESTAMP(6)+INTERVAL 10 MINUTE)`
	mock.ExpectExec(regexp.QuoteMeta(reserveSQL)).WithArgs(newID, 2).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE embedding_daily_usage SET reserved_tokens=reserved_tokens+? WHERE usage_day=?`)).WithArgs(2, day).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := store.ReserveEmbeddingUsage(context.Background(), newID, 2, 10); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCommitEmbeddingUsageReconcilesExactlyOnce(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := EmbeddingBudgetStore{DB: db}
	id := "12345678-1234-4234-8234-123456789abc"
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT DATE_FORMAT(usage_day,'%Y-%m-%d') FROM embedding_usage_reservations WHERE request_id=?`)).WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"usage_day"}).AddRow("2026-11-22"))
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT committed_tokens FROM embedding_daily_usage WHERE usage_day=? FOR UPDATE`)).WithArgs("2026-11-22").WillReturnRows(sqlmock.NewRows([]string{"committed_tokens"}).AddRow(4))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT reserved_tokens,COALESCE(actual_tokens,0),status FROM embedding_usage_reservations WHERE request_id=? FOR UPDATE`)).WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"reserved_tokens", "actual_tokens", "status"}).AddRow(8, 0, "reserved"))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE embedding_daily_usage SET reserved_tokens=reserved_tokens-?,committed_tokens=committed_tokens+? WHERE usage_day=? AND reserved_tokens>=?`)).WithArgs(8, 3, "2026-11-22", 8).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE embedding_usage_reservations SET status='committed',actual_tokens=? WHERE request_id=? AND status='reserved'`)).WithArgs(3, id).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := store.CommitEmbeddingUsage(context.Background(), id, 3); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseEmbeddingUsageIsIdempotent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := EmbeddingBudgetStore{DB: db}
	id := "12345678-1234-4234-8234-123456789abc"
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT DATE_FORMAT(usage_day,'%Y-%m-%d') FROM embedding_usage_reservations WHERE request_id=?`)).WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"usage_day"}).AddRow("2026-11-22"))
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT reserved_tokens FROM embedding_daily_usage WHERE usage_day=? FOR UPDATE`)).WithArgs("2026-11-22").WillReturnRows(sqlmock.NewRows([]string{"reserved_tokens"}).AddRow(5))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT reserved_tokens,status FROM embedding_usage_reservations WHERE request_id=? FOR UPDATE`)).WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"reserved_tokens", "status"}).AddRow(5, "released"))
	mock.ExpectCommit()
	if err := store.ReleaseEmbeddingUsage(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
