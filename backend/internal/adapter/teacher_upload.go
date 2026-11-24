package adapter

import (
	"context"
	"database/sql"
	"errors"
	"group-platform/internal/repository"
)

type TeacherUploadStore struct {
	DB   *sql.DB
	Root string
}

func (s TeacherUploadStore) Find(ctx context.Context, actor, key string) (repository.TeacherOriginalReference, bool, error) {
	var d repository.TeacherOriginalReference
	if s.DB == nil {
		return d, false, errors.New("upload unavailable")
	}
	var async bool
	if err := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?)`, actor, key).Scan(&async); err != nil {
		return d, false, errors.New("upload unavailable")
	}
	if async {
		return d, false, repository.ErrTeacherUploadConflict
	}
	err := s.DB.QueryRowContext(ctx, `SELECT id,request_hash,review_status FROM teacher_source_documents WHERE submitted_by=? AND idempotency_key=?`, actor, key).Scan(&d.ID, &d.RequestHash, &d.ReviewStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return d, false, nil
	}
	if err != nil {
		return d, false, errors.New("upload unavailable")
	}
	return d, true, nil
}
func (s TeacherUploadStore) Save(ctx context.Context, d repository.TeacherOriginalReference) error {
	return (MySQLTeacherOriginalWriter{DB: s.DB, Document: d}).CommitOriginalReference(ctx, d.ID)
}
func (s TeacherUploadStore) Integrity(ctx context.Context, actor, id string) error {
	if s.DB == nil {
		return errors.New("upload unavailable")
	}
	var key string
	err := s.DB.QueryRowContext(ctx, `SELECT file_key FROM teacher_source_documents WHERE id=? AND submitted_by=?`, id, actor).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.ErrTeacherUploadNotFound
	}
	if err != nil {
		return errors.New("upload unavailable")
	}
	return CheckTeacherOriginal(ctx, s.DB, s.Root, key)
}
