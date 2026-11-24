package adapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
)

func (s ExtractionStore) FindTask(ctx context.Context, actor, key string) (repository.ExtractionTask, bool, error) {
	var task repository.ExtractionTask
	var raw []byte
	if s.DB == nil {
		return task, false, errExtractionStore
	}
	err := s.DB.QueryRowContext(ctx, `SELECT metadata,state,attempts,failure_code FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?`, actor, key).Scan(&raw, &task.State, &task.Attempts, &task.FailureCode)
	if errors.Is(err, sql.ErrNoRows) {
		var exists bool
		if e := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM teacher_source_documents WHERE submitted_by=? AND idempotency_key=?)`, actor, key).Scan(&exists); e != nil {
			return task, false, errExtractionStore
		}
		if exists {
			return task, false, repository.ErrTeacherUploadConflict
		}
		return task, false, nil
	}
	if err != nil || json.Unmarshal(raw, &task.Document) != nil || task.Document.TeacherID != actor || task.Document.IdempotencyKey != key {
		return task, false, errExtractionStore
	}
	return task, true, nil
}
func (s ExtractionStore) Task(ctx context.Context, actor, id string) (repository.ExtractionTask, error) {
	var task repository.ExtractionTask
	var raw []byte
	if s.DB == nil {
		return task, errExtractionStore
	}
	err := s.DB.QueryRowContext(ctx, `SELECT metadata,state,attempts,failure_code FROM teacher_extraction_tasks WHERE id=? AND teacher_id=?`, id, actor).Scan(&raw, &task.State, &task.Attempts, &task.FailureCode)
	if errors.Is(err, sql.ErrNoRows) {
		return task, repository.ErrTeacherUploadNotFound
	}
	if err != nil || json.Unmarshal(raw, &task.Document) != nil || task.Document.TeacherID != actor || task.Document.ID != id {
		return task, errExtractionStore
	}
	return task, nil
}
