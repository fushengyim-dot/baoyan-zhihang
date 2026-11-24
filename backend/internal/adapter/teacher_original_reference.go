package adapter

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"group-platform/internal/repository"
)

// MySQLTeacherOriginalWriter is constructed only after the caller validates
// the upload and extracts its private review candidate.
type MySQLTeacherOriginalWriter struct {
	DB       *sql.DB
	Document repository.TeacherOriginalReference
}

func (w MySQLTeacherOriginalWriter) ValidateOriginal(key string, data []byte) error {
	if key == "" || w.Document.ID != key || len(data) == 0 || len(data) > 25<<20 || w.Document.SizeBytes != int64(len(data)) {
		return errors.New("original metadata invalid")
	}
	sum := sha256.Sum256(data)
	if w.Document.SHA256 != hex.EncodeToString(sum[:]) {
		return errors.New("original metadata invalid")
	}
	return nil
}

func (w MySQLTeacherOriginalWriter) CommitOriginalReference(ctx context.Context, key string) error {
	if w.DB == nil || key == "" || w.Document.ID != key {
		return errors.New("original reference unavailable")
	}
	d := w.Document
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil {
		return errors.New("original reference unavailable")
	}
	defer tx.Rollback()
	var active bool
	if err = tx.QueryRowContext(ctx, `SELECT active AND role='teacher' FROM synthetic_accounts WHERE id=? FOR UPDATE`, d.TeacherID).Scan(&active); err != nil || !active {
		return errors.New("original reference unavailable")
	}
	var async bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?)`, d.TeacherID, d.IdempotencyKey).Scan(&async); err != nil {
		return errors.New("original reference unavailable")
	}
	if async {
		return repository.ErrTeacherUploadConflict
	}
	var discovery any
	if d.DiscoveryURL != "" {
		discovery = d.DiscoveryURL
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO teacher_source_documents
		(id,title,institution,official_url,discovery_url,file_name,document_format,file_key,sha256,size_bytes,page_count,submitted_by,submitted_at,review_status,idempotency_key,request_hash,extracted_text,passages_json)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,'pending',?,?,?,?)`, d.ID, d.Title, d.Institution, d.OfficialURL, discovery, d.FileName, d.Format, key, d.SHA256, d.SizeBytes, d.PageCount, d.TeacherID, d.SubmittedAt, d.IdempotencyKey, d.RequestHash, d.ExtractedText, d.PassagesJSON)
	if err != nil {
		return errors.New("original reference unavailable")
	}
	if err = tx.Commit(); err != nil {
		return repository.ErrOriginalCommitUnknown
	}
	return nil
}

// TeacherOriginalReferenced reports whether a committed synchronous
// document or durable extraction task references the key. A negative result does not authorize deletion.
func TeacherOriginalReferenced(ctx context.Context, db *sql.DB, key string) (bool, error) {
	if db == nil {
		return false, errors.New("original reference unavailable")
	}
	var referenced bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM teacher_source_documents WHERE file_key = ? UNION ALL SELECT 1 FROM teacher_extraction_tasks WHERE id=?)`, key, key).Scan(&referenced); err != nil {
		return false, errors.New("original reference unavailable")
	}
	return referenced, nil
}
