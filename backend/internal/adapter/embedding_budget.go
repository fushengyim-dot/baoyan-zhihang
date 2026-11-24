package adapter

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"group-platform/internal/repository"
)

const embeddingReservationTTLMinutes = 10

type EmbeddingBudgetStore struct{ DB *sql.DB }

var _ repository.EmbeddingUsageBudget = EmbeddingBudgetStore{}

func (s EmbeddingBudgetStore) ReserveEmbeddingUsage(ctx context.Context, id string, tokens, limit int) error {
	if !validEmbeddingReservationID(id) || tokens < 1 || limit < 1 || tokens > limit {
		return repository.ErrEmbeddingReservationConflict
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return errors.New("embedding usage unavailable")
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT IGNORE INTO embedding_daily_usage(usage_day,committed_tokens,reserved_tokens) VALUES(UTC_DATE(),0,0)`); err != nil {
		return errors.New("embedding usage unavailable")
	}
	var usageDay string
	var committed, reserved int64
	if err = tx.QueryRowContext(ctx, `SELECT DATE_FORMAT(usage_day,'%Y-%m-%d'),committed_tokens,reserved_tokens FROM embedding_daily_usage WHERE usage_day=UTC_DATE() FOR UPDATE`).Scan(&usageDay, &committed, &reserved); err != nil {
		return errors.New("embedding usage unavailable")
	}
	if err = releaseExpiredEmbeddingReservations(ctx, tx, usageDay); err != nil {
		return errors.New("embedding usage unavailable")
	}
	if err = tx.QueryRowContext(ctx, `SELECT committed_tokens,reserved_tokens FROM embedding_daily_usage WHERE usage_day=? FOR UPDATE`, usageDay).Scan(&committed, &reserved); err != nil {
		return errors.New("embedding usage unavailable")
	}
	var existingID string
	err = tx.QueryRowContext(ctx, `SELECT request_id FROM embedding_usage_reservations WHERE request_id=?`, id).Scan(&existingID)
	if err == nil {
		return repository.ErrEmbeddingReservationConflict
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return errors.New("embedding usage unavailable")
	}
	used := committed + reserved
	if used < 0 || used > int64(limit) || int64(tokens) > int64(limit)-used {
		return repository.ErrEmbeddingBudgetExceeded
	}
	insertReservation := fmt.Sprintf(`INSERT INTO embedding_usage_reservations(request_id,usage_day,reserved_tokens,status,expires_at) VALUES(?,UTC_DATE(),?,'reserved',UTC_TIMESTAMP(6)+INTERVAL %d MINUTE)`, embeddingReservationTTLMinutes)
	if _, err = tx.ExecContext(ctx, insertReservation, id, tokens); err != nil {
		return errors.New("embedding usage unavailable")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE embedding_daily_usage SET reserved_tokens=reserved_tokens+? WHERE usage_day=?`, tokens, usageDay); err != nil {
		return errors.New("embedding usage unavailable")
	}
	if err = tx.Commit(); err != nil {
		return errors.New("embedding usage unavailable")
	}
	return nil
}

func releaseExpiredEmbeddingReservations(ctx context.Context, tx *sql.Tx, day string) error {
	rows, err := tx.QueryContext(ctx, `SELECT request_id,reserved_tokens FROM embedding_usage_reservations WHERE usage_day=? AND status='reserved' AND expires_at<UTC_TIMESTAMP(6) FOR UPDATE`, day)
	if err != nil {
		return err
	}
	type expired struct {
		id     string
		tokens int
	}
	var items []expired
	total := int64(0)
	for rows.Next() {
		var item expired
		if err := rows.Scan(&item.id, &item.tokens); err != nil {
			rows.Close()
			return err
		}
		total += int64(item.tokens)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, item := range items {
		if err := embeddingBudgetAffectOne(tx.ExecContext(ctx, `UPDATE embedding_usage_reservations SET status='released' WHERE request_id=? AND status='reserved'`, item.id)); err != nil {
			return err
		}
	}
	if total > 0 {
		if err := embeddingBudgetAffectOne(tx.ExecContext(ctx, `UPDATE embedding_daily_usage SET reserved_tokens=reserved_tokens-? WHERE usage_day=? AND reserved_tokens>=?`, total, day, total)); err != nil {
			return err
		}
	}
	return nil
}

func (s EmbeddingBudgetStore) CommitEmbeddingUsage(ctx context.Context, id string, actual int) error {
	if !validEmbeddingReservationID(id) || actual < 0 {
		return repository.ErrEmbeddingReservationConflict
	}
	var day string
	if err := s.DB.QueryRowContext(ctx, `SELECT DATE_FORMAT(usage_day,'%Y-%m-%d') FROM embedding_usage_reservations WHERE request_id=?`, id).Scan(&day); err != nil {
		return embeddingBudgetReadError(err)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return errors.New("embedding usage unavailable")
	}
	defer tx.Rollback()
	var ignored int64
	if err = tx.QueryRowContext(ctx, `SELECT committed_tokens FROM embedding_daily_usage WHERE usage_day=? FOR UPDATE`, day).Scan(&ignored); err != nil {
		return errors.New("embedding usage unavailable")
	}
	var reserved, priorActual int
	var status string
	err = tx.QueryRowContext(ctx, `SELECT reserved_tokens,COALESCE(actual_tokens,0),status FROM embedding_usage_reservations WHERE request_id=? FOR UPDATE`, id).Scan(&reserved, &priorActual, &status)
	if err != nil {
		return embeddingBudgetReadError(err)
	}
	if status == "committed" {
		if priorActual != actual {
			return repository.ErrEmbeddingReservationConflict
		}
		return tx.Commit()
	}
	if status != "reserved" || actual > reserved {
		return repository.ErrEmbeddingReservationConflict
	}
	if err = embeddingBudgetAffectOne(tx.ExecContext(ctx, `UPDATE embedding_daily_usage SET reserved_tokens=reserved_tokens-?,committed_tokens=committed_tokens+? WHERE usage_day=? AND reserved_tokens>=?`, reserved, actual, day, reserved)); err != nil {
		return errors.New("embedding usage unavailable")
	}
	if err = embeddingBudgetAffectOne(tx.ExecContext(ctx, `UPDATE embedding_usage_reservations SET status='committed',actual_tokens=? WHERE request_id=? AND status='reserved'`, actual, id)); err != nil {
		return errors.New("embedding usage unavailable")
	}
	if err = tx.Commit(); err != nil {
		return errors.New("embedding usage unavailable")
	}
	return nil
}

func (s EmbeddingBudgetStore) ReleaseEmbeddingUsage(ctx context.Context, id string) error {
	if !validEmbeddingReservationID(id) {
		return repository.ErrEmbeddingReservationConflict
	}
	var day string
	if err := s.DB.QueryRowContext(ctx, `SELECT DATE_FORMAT(usage_day,'%Y-%m-%d') FROM embedding_usage_reservations WHERE request_id=?`, id).Scan(&day); err != nil {
		return embeddingBudgetReadError(err)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return errors.New("embedding usage unavailable")
	}
	defer tx.Rollback()
	var ignored int64
	if err = tx.QueryRowContext(ctx, `SELECT reserved_tokens FROM embedding_daily_usage WHERE usage_day=? FOR UPDATE`, day).Scan(&ignored); err != nil {
		return errors.New("embedding usage unavailable")
	}
	var reserved int
	var status string
	if err = tx.QueryRowContext(ctx, `SELECT reserved_tokens,status FROM embedding_usage_reservations WHERE request_id=? FOR UPDATE`, id).Scan(&reserved, &status); err != nil {
		return embeddingBudgetReadError(err)
	}
	if status == "released" {
		return tx.Commit()
	}
	if status != "reserved" {
		return repository.ErrEmbeddingReservationConflict
	}
	if err = embeddingBudgetAffectOne(tx.ExecContext(ctx, `UPDATE embedding_daily_usage SET reserved_tokens=reserved_tokens-? WHERE usage_day=? AND reserved_tokens>=?`, reserved, day, reserved)); err != nil {
		return errors.New("embedding usage unavailable")
	}
	if err = embeddingBudgetAffectOne(tx.ExecContext(ctx, `UPDATE embedding_usage_reservations SET status='released' WHERE request_id=? AND status='reserved'`, id)); err != nil {
		return errors.New("embedding usage unavailable")
	}
	if err = tx.Commit(); err != nil {
		return errors.New("embedding usage unavailable")
	}
	return nil
}

func validEmbeddingReservationID(id string) bool {
	if len(id) != 36 || id[8] != '-' || id[13] != '-' || id[18] != '-' || id[23] != '-' {
		return false
	}
	decoded, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	return err == nil && len(decoded) == 16
}

func embeddingBudgetReadError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return repository.ErrEmbeddingReservationConflict
	}
	return errors.New("embedding usage unavailable")
}

func embeddingBudgetAffectOne(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil || rows != 1 {
		return errors.New("embedding usage state conflict")
	}
	return nil
}
