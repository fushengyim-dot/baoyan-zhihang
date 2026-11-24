package adapter

import (
	"context"
	"database/sql"

	"group-platform/internal/repository"
)

var _ repository.StudentInteractionStore = N3Store{}

func (s N3Store) RecordInformationSearch(ctx context.Context, owner, key, requestHash string, resultCount int) error {
	if resultCount < 0 || resultCount > 20 {
		return repository.ErrNotFound
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var locked string
	if err = tx.QueryRowContext(ctx, `SELECT id FROM synthetic_accounts WHERE id=? AND role='student' FOR UPDATE`, owner).Scan(&locked); err != nil {
		if err == sql.ErrNoRows {
			return repository.ErrNotFound
		}
		return err
	}
	var priorHash string
	err = tx.QueryRowContext(ctx, `SELECT request_hash FROM student_interaction_events WHERE account_id=? AND idempotency_key=?`, owner, key).Scan(&priorHash)
	if err == nil {
		if priorHash != requestHash {
			return repository.ErrIdempotencyConflict
		}
		return tx.Commit()
	}
	if err != sql.ErrNoRows {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO student_interaction_events(id,account_id,event_type,result_count,idempotency_key,request_hash,created_at) VALUES(UUID(),?,'information_search_completed',?,?,?,UTC_TIMESTAMP(6))`, owner, resultCount, key, requestHash); err != nil {
		return err
	}
	return tx.Commit()
}
