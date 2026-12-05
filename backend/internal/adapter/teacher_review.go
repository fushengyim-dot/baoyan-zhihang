package adapter

import (
	"context"
	"database/sql"
	"errors"
	"group-platform/internal/repository"
)

type TeacherReviewStore struct{ DB *sql.DB }

func reviewError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return repository.ErrTeacherUploadNotFound
	}
	return errors.New("review unavailable")
}
func (s TeacherReviewStore) ReadReview(ctx context.Context, actor, id string) (repository.TeacherReview, error) {
	var r repository.TeacherReview
	err := s.DB.QueryRowContext(ctx, `SELECT d.id,COALESCE(r.corrected_text,d.extracted_text),COALESCE(r.institution,''),COALESCE(r.official_url,''),COALESCE(r.version,0),COALESCE(r.status,'pending') FROM teacher_source_documents d LEFT JOIN teacher_document_reviews r ON r.document_id=d.id WHERE d.id=? AND d.submitted_by=?`, id, actor).Scan(&r.ID, &r.Text, &r.Institution, &r.OfficialURL, &r.Version, &r.Status)
	if err != nil {
		return r, reviewError(err)
	}
	return r, nil
}
func lockTeacherReview(ctx context.Context, tx *sql.Tx, actor, id string) (repository.TeacherReview, error) {
	r := repository.TeacherReview{ID: id, Status: "pending"}
	if err := tx.QueryRowContext(ctx, `SELECT extracted_text FROM teacher_source_documents WHERE id=? AND submitted_by=? FOR UPDATE`, id, actor).Scan(&r.Text); err != nil {
		return r, reviewError(err)
	}
	err := tx.QueryRowContext(ctx, `SELECT corrected_text,institution,official_url,version,status FROM teacher_document_reviews WHERE document_id=? FOR UPDATE`, id).Scan(&r.Text, &r.Institution, &r.OfficialURL, &r.Version, &r.Status)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return r, reviewError(err)
	}
	return r, nil
}
func reviewCommit(tx *sql.Tx) error {
	if err := tx.Commit(); err != nil {
		return repository.ErrOriginalCommitUnknown
	}
	return nil
}
func (s TeacherReviewStore) CorrectReview(ctx context.Context, actor, id string, in repository.ReviewInput) (repository.TeacherReview, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return repository.TeacherReview{}, reviewError(err)
	}
	defer tx.Rollback()
	r, err := lockTeacherReview(ctx, tx, actor, id)
	if err != nil {
		return r, err
	}
	if r.Version > 0 && r.Text == in.Text && r.Institution == in.Institution && r.OfficialURL == in.OfficialURL {
		return r, nil
	}
	if r.Version != in.ExpectedVersion {
		return r, repository.ErrReviewConflict
	}
	r.Text, r.Institution, r.OfficialURL, r.Version, r.Status = in.Text, in.Institution, in.OfficialURL, r.Version+1, "reviewed"
	_, err = tx.ExecContext(ctx, `INSERT INTO teacher_document_reviews(document_id,corrected_text,institution,official_url,version,status) VALUES(?,?,?,?,?,'reviewed') ON DUPLICATE KEY UPDATE corrected_text=VALUES(corrected_text),institution=VALUES(institution),official_url=VALUES(official_url),version=VALUES(version),status='reviewed',reviewed_at=CURRENT_TIMESTAMP(6),updated_at=CURRENT_TIMESTAMP(6)`, id, r.Text, r.Institution, r.OfficialURL, r.Version)
	if err != nil {
		return r, reviewError(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_document_revisions(document_id,version,corrected_text,institution,official_url) VALUES(?,?,?,?,?)`, id, r.Version, r.Text, r.Institution, r.OfficialURL); err != nil {
		return r, reviewError(err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE teacher_source_documents SET review_status='reviewed' WHERE id=?`, id); err != nil {
		return r, reviewError(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_document_events(document_id,actor_id,action,version) VALUES(?,?,'review',?)`, id, actor, r.Version); err != nil {
		return r, reviewError(err)
	}
	return r, reviewCommit(tx)
}
func (s TeacherReviewStore) SetPublication(ctx context.Context, actor, id string, version int64, publish bool) (repository.TeacherReview, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return repository.TeacherReview{}, reviewError(err)
	}
	defer tx.Rollback()
	r, err := lockTeacherReview(ctx, tx, actor, id)
	if err != nil {
		return r, err
	}
	if r.Version != version || r.Version < 1 {
		return r, repository.ErrReviewConflict
	}
	target := "withdrawn"
	action := "withdraw"
	if publish {
		target = "published"
		action = "publish"
	}
	if r.Status == target {
		return r, nil
	}
	if publish && r.Status != "reviewed" && r.Status != "withdrawn" {
		return r, repository.ErrReviewConflict
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM teacher_document_chunks WHERE document_id=?`, id); err != nil {
		return r, reviewError(err)
	}
	if publish {
		runes := []rune(r.Text)
		for offset, ordinal := 0, 0; offset < len(runes); offset, ordinal = offset+1200, ordinal+1 {
			end := offset + 1200
			if end > len(runes) {
				end = len(runes)
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_document_chunks(document_id,ordinal,body) VALUES(?,?,?)`, id, ordinal, string(runes[offset:end])); err != nil {
				return r, reviewError(err)
			}
		}
	}
	if publish {
		_, err = tx.ExecContext(ctx, `INSERT INTO teacher_document_publication(document_id,version) VALUES(?,?) ON DUPLICATE KEY UPDATE version=VALUES(version)`, id, r.Version)
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM teacher_document_publication WHERE document_id=?`, id)
	}
	if err != nil {
		return r, reviewError(err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE teacher_document_reviews SET status=?,updated_at=CURRENT_TIMESTAMP(6) WHERE document_id=?`, target, id); err != nil {
		return r, reviewError(err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE teacher_source_documents SET review_status=? WHERE id=?`, target, id); err != nil {
		return r, reviewError(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_document_events(document_id,actor_id,action,version) VALUES(?,?,?,?)`, id, actor, action, version); err != nil {
		return r, reviewError(err)
	}
	r.Status = target
	return r, reviewCommit(tx)
}
func (s TeacherReviewStore) SearchPublished(ctx context.Context, q string) ([]repository.PublishedChunk, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT d.id,c.ordinal,d.title,c.body,r.institution,r.official_url FROM teacher_document_chunks c JOIN teacher_document_publication p ON p.document_id=c.document_id JOIN teacher_document_revisions r ON r.document_id=p.document_id AND r.version=p.version JOIN teacher_source_documents d ON d.id=c.document_id WHERE LOCATE(?,c.body)>0 ORDER BY d.id,c.ordinal LIMIT 20`, q)
	if err != nil {
		return nil, reviewError(err)
	}
	defer rows.Close()
	out := make([]repository.PublishedChunk, 0)
	for rows.Next() {
		var c repository.PublishedChunk
		if err = rows.Scan(&c.ID, &c.Ordinal, &c.Title, &c.Text, &c.Institution, &c.OfficialURL); err != nil {
			return nil, reviewError(err)
		}
		out = append(out, c)
	}
	if err = rows.Err(); err != nil {
		return nil, reviewError(err)
	}
	return out, nil
}

// Documents lists one teacher's uploaded source documents with the review state
// and how many chunks are currently published. Body text stays out of the list.
func (s TeacherReviewStore) Documents(ctx context.Context, actor string) ([]repository.DocumentSummary, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT d.id,d.title,d.file_name,d.document_format,
COALESCE(r.status,d.review_status,'pending'),COALESCE(r.version,0),
COALESCE(NULLIF(r.institution,''),d.institution),COALESCE(NULLIF(r.official_url,''),d.official_url),
(SELECT COUNT(*) FROM teacher_document_chunks c WHERE c.document_id=d.id),
CHAR_LENGTH(COALESCE(r.corrected_text,d.extracted_text)),
DATE_FORMAT(d.submitted_at,'%Y-%m-%d %H:%i')
FROM teacher_source_documents d LEFT JOIN teacher_document_reviews r ON r.document_id=d.id
WHERE d.submitted_by=? ORDER BY d.submitted_at DESC LIMIT 200`, actor)
	if err != nil {
		return nil, reviewError(err)
	}
	defer rows.Close()
	out := []repository.DocumentSummary{}
	for rows.Next() {
		var item repository.DocumentSummary
		if err := rows.Scan(&item.ID, &item.Title, &item.FileName, &item.Format, &item.Status, &item.Version,
			&item.Institution, &item.OfficialURL, &item.Chunks, &item.Chars, &item.SubmittedAt); err != nil {
			return nil, reviewError(err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, reviewError(err)
	}
	return out, nil
}
