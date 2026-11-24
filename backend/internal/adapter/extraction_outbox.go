package adapter

import (
	"context"
	"database/sql"
	"errors"
	"group-platform/internal/repository"
)

func (s ExtractionStore) Next(ctx context.Context) (repository.ExtractionOutboxItem, bool, error) {
	var item repository.ExtractionOutboxItem
	if s.DB == nil {
		return item, false, errExtractionStore
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return item, false, errExtractionStore
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `SELECT task_id,generation FROM teacher_extraction_outbox WHERE dispatched_at IS NULL AND available_at<=UTC_TIMESTAMP(6) AND (relay_until IS NULL OR relay_until<=UTC_TIMESTAMP(6)) ORDER BY available_at,task_id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&item.TaskID, &item.Generation)
	if errors.Is(err, sql.ErrNoRows) {
		return item, false, nil
	}
	if err != nil {
		return item, false, errExtractionStore
	}
	item.Token = extractionToken()
	if _, err = tx.ExecContext(ctx, `UPDATE teacher_extraction_outbox SET relay_token=?,relay_until=DATE_ADD(UTC_TIMESTAMP(6),INTERVAL 30 SECOND) WHERE task_id=? AND generation=?`, item.Token, item.TaskID, item.Generation); err != nil {
		return item, false, errExtractionStore
	}
	if err = extractionCommit(tx); err != nil {
		return item, false, err
	}
	return item, true, nil
}
func (s ExtractionStore) Mark(ctx context.Context, item repository.ExtractionOutboxItem) error {
	if s.DB == nil {
		return errExtractionStore
	}
	return extractionChanged(s.DB.ExecContext(ctx, `UPDATE teacher_extraction_outbox SET dispatched_at=UTC_TIMESTAMP(6),relay_token=NULL,relay_until=NULL WHERE task_id=? AND generation=? AND relay_token=? AND relay_until>UTC_TIMESTAMP(6) AND dispatched_at IS NULL`, item.TaskID, item.Generation, item.Token))
}

// Recover is bounded and locks tasks before outbox rows, like Complete/Fail.
func (s ExtractionStore) Recover(ctx context.Context) error {
	if s.DB == nil {
		return errExtractionStore
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return errExtractionStore
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id,attempts FROM teacher_extraction_tasks WHERE (state='processing' AND lease_until<=UTC_TIMESTAMP(6)) OR (state='pending' AND retry_at<=UTC_TIMESTAMP(6) AND updated_at<=DATE_SUB(UTC_TIMESTAMP(6),INTERVAL 60 SECOND)) ORDER BY id LIMIT 50 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return errExtractionStore
	}
	type task struct {
		id       string
		attempts int
	}
	var tasks []task
	for rows.Next() {
		var t task
		if rows.Scan(&t.id, &t.attempts) != nil {
			rows.Close()
			return errExtractionStore
		}
		tasks = append(tasks, t)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return errExtractionStore
	}
	for _, t := range tasks {
		state := "pending"
		code := ""
		if t.attempts >= 5 {
			state = "failed"
			code = "attempts_exhausted"
		}
		if _, err = tx.ExecContext(ctx, `UPDATE teacher_extraction_tasks SET state=?,failure_code=?,lease_token=NULL,lease_until=NULL,updated_at=UTC_TIMESTAMP(6) WHERE id=?`, state, code, t.id); err != nil {
			return errExtractionStore
		}
		if state == "pending" {
			if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_extraction_outbox(task_id) VALUES(?) ON DUPLICATE KEY UPDATE generation=generation+1,available_at=UTC_TIMESTAMP(6),dispatched_at=NULL,relay_token=NULL,relay_until=NULL`, t.id); err != nil {
				return errExtractionStore
			}
		}
	}
	return extractionCommit(tx)
}
