package adapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"strings"
	"unicode/utf8"
)

// Enqueue accepts already-staged original metadata. It never deletes originals on error.
// An explicit async service must verify original bytes before calling this method.
func (s ExtractionStore) Enqueue(ctx context.Context, d repository.TeacherOriginalReference) (string, error) {
	if s.DB == nil || !validExtractionMetadata(d) {
		return "", errExtractionStore
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return "", errExtractionStore
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", errExtractionStore
	}
	defer tx.Rollback()
	var active bool
	if err = tx.QueryRowContext(ctx, `SELECT active AND role='teacher' FROM synthetic_accounts WHERE id=? FOR UPDATE`, d.TeacherID).Scan(&active); err != nil || !active {
		if err == nil || errors.Is(err, sql.ErrNoRows) {
			return "", repository.ErrExtractionForbidden
		}
		return "", errExtractionStore
	}
	// Serialize same actor and key, including synchronous documents already created.
	var id, hash string
	err = tx.QueryRowContext(ctx, `SELECT id,request_hash FROM teacher_source_documents WHERE submitted_by=? AND idempotency_key=?`, d.TeacherID, d.IdempotencyKey).Scan(&id, &hash)
	if err == nil {
		return "", repository.ErrTeacherUploadConflict
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", errExtractionStore
	}
	err = tx.QueryRowContext(ctx, `SELECT id,request_hash FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?`, d.TeacherID, d.IdempotencyKey).Scan(&id, &hash)
	if err == nil {
		if hash != d.RequestHash {
			return "", repository.ErrTeacherUploadConflict
		}
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", errExtractionStore
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO teacher_extraction_tasks(id,teacher_id,idempotency_key,request_hash,metadata) VALUES(?,?,?,?,?)`, d.ID, d.TeacherID, d.IdempotencyKey, d.RequestHash, string(raw))
	if err != nil {
		return "", errExtractionStore
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_extraction_outbox(task_id) VALUES(?)`, d.ID); err != nil {
		return "", errExtractionStore
	}
	if err = extractionCommit(tx); err != nil {
		return "", err
	}
	return d.ID, nil
}
func validExtractionMetadata(d repository.TeacherOriginalReference) bool {
	if _, err := teacherOriginalPath("private", d.ID); err != nil {
		return false
	}
	if d.TeacherID == "" || len(d.TeacherID) > 36 || d.SubmittedAt.IsZero() || d.SizeBytes < 1 || d.SizeBytes > 25<<20 || utf8.RuneCountInString(strings.TrimSpace(d.Title)) < 1 || utf8.RuneCountInString(d.Title) > 200 || !utf8.ValidString(d.Title) {
		return false
	}
	if len(d.FileName) < 1 || len(d.FileName) > 255 || strings.ContainsAny(d.FileName, "/\\\x00\r\n") || !utf8.ValidString(d.FileName) {
		return false
	}
	if d.Format != "png" && d.Format != "pdf" && d.Format != "docx" {
		return false
	}
	if !strings.HasSuffix(strings.ToLower(d.FileName), "."+d.Format) {
		return false
	}
	for _, v := range []string{d.SHA256, d.RequestHash} {
		if len(v) != 64 {
			return false
		}
		for _, c := range v {
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
				return false
			}
		}
	}
	if len(d.IdempotencyKey) < 1 || len(d.IdempotencyKey) > 128 {
		return false
	}
	for _, c := range d.IdempotencyKey {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return d.Institution == "" && d.OfficialURL == "" && d.DiscoveryURL == "" && d.ExtractedText == "" && d.PassagesJSON == "" && d.PageCount == 0
}
