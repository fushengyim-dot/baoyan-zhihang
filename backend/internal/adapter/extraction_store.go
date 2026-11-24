package adapter

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"time"
)

var errExtractionStore = errors.New("extraction persistence unavailable")

type ExtractionStore struct{ DB *sql.DB }

func extractionToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("random source unavailable")
	}
	return hex.EncodeToString(b)
}
func extractionCommit(tx *sql.Tx) error {
	if tx.Commit() != nil {
		return repository.ErrOriginalCommitUnknown
	}
	return nil
}
func (s ExtractionStore) ActiveTeacher(ctx context.Context, id string) (bool, error) {
	var active bool
	if s.DB == nil {
		return false, errExtractionStore
	}
	err := s.DB.QueryRowContext(ctx, `SELECT active AND role='teacher' FROM synthetic_accounts WHERE id=?`, id).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, errExtractionStore
	}
	return active, nil
}
func (s ExtractionStore) Claim(ctx context.Context, id string) (repository.ExtractionLease, repository.ExtractionClaimState, error) {
	var lease repository.ExtractionLease
	if _, err := teacherOriginalPath("private", id); err != nil || s.DB == nil {
		return lease, repository.ExtractionBusy, errExtractionStore
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return lease, repository.ExtractionBusy, errExtractionStore
	}
	defer tx.Rollback()
	var state string
	var attempts int
	var ready bool
	var metadata []byte
	err = tx.QueryRowContext(ctx, `SELECT state,attempts,retry_at<=UTC_TIMESTAMP(6) AND (lease_until IS NULL OR lease_until<=UTC_TIMESTAMP(6)),metadata FROM teacher_extraction_tasks WHERE id=? FOR UPDATE`, id).Scan(&state, &attempts, &ready, &metadata)
	if errors.Is(err, sql.ErrNoRows) {
		return lease, repository.ExtractionTerminal, nil
	}
	if err != nil {
		return lease, repository.ExtractionBusy, errExtractionStore
	}
	if state == "succeeded" || state == "failed" {
		return lease, repository.ExtractionTerminal, nil
	}
	if !ready {
		return lease, repository.ExtractionBusy, nil
	}
	if attempts >= 5 {
		if _, err = tx.ExecContext(ctx, `UPDATE teacher_extraction_tasks SET state='failed',failure_code='attempts_exhausted',lease_token=NULL,lease_until=NULL,updated_at=UTC_TIMESTAMP(6) WHERE id=?`, id); err != nil {
			return lease, repository.ExtractionBusy, errExtractionStore
		}
		if err = extractionCommit(tx); err != nil {
			return lease, repository.ExtractionBusy, err
		}
		return lease, repository.ExtractionTerminal, nil
	}
	if json.Unmarshal(metadata, &lease.Document) != nil || lease.Document.ID != id {
		return lease, repository.ExtractionBusy, errExtractionStore
	}
	lease.Token = extractionToken()
	if _, err = tx.ExecContext(ctx, `UPDATE teacher_extraction_tasks SET state='processing',attempts=attempts+1,lease_token=?,lease_until=DATE_ADD(UTC_TIMESTAMP(6),INTERVAL 90 SECOND),updated_at=UTC_TIMESTAMP(6) WHERE id=?`, lease.Token, id); err != nil {
		return lease, repository.ExtractionBusy, errExtractionStore
	}
	var micros int64
	if err = tx.QueryRowContext(ctx, `SELECT CAST(UNIX_TIMESTAMP(lease_until)*1000000 AS SIGNED) FROM teacher_extraction_tasks WHERE id=?`, id).Scan(&micros); err != nil {
		return lease, repository.ExtractionBusy, errExtractionStore
	}
	lease.ExpiresAt = time.UnixMicro(micros)
	if err = extractionCommit(tx); err != nil {
		return lease, repository.ExtractionBusy, err
	}
	return lease, repository.ExtractionClaimed, nil
}
func lockExtraction(ctx context.Context, tx *sql.Tx, l repository.ExtractionLease) (repository.TeacherOriginalReference, int, error) {
	var d repository.TeacherOriginalReference
	var raw []byte
	var attempts int
	err := tx.QueryRowContext(ctx, `SELECT metadata,attempts FROM teacher_extraction_tasks WHERE id=? AND state='processing' AND lease_token=? AND lease_until>UTC_TIMESTAMP(6) FOR UPDATE`, l.Document.ID, l.Token).Scan(&raw, &attempts)
	if err != nil || json.Unmarshal(raw, &d) != nil || d.ID != l.Document.ID {
		return d, 0, errExtractionStore
	}
	return d, attempts, nil
}
func extractionChanged(result sql.Result, err error) error {
	if err != nil {
		return errExtractionStore
	}
	n, e := result.RowsAffected()
	if e != nil || n != 1 {
		return errExtractionStore
	}
	return nil
}
func (s ExtractionStore) Complete(ctx context.Context, l repository.ExtractionLease, out repository.ExtractedDocument) error {
	if s.DB == nil {
		return errExtractionStore
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return errExtractionStore
	}
	defer tx.Rollback()
	d, _, err := lockExtraction(ctx, tx, l)
	if err != nil {
		return err
	}
	var active bool
	if err = tx.QueryRowContext(ctx, `SELECT active AND role='teacher' FROM synthetic_accounts WHERE id=? FOR UPDATE`, d.TeacherID).Scan(&active); err != nil || !active {
		return errExtractionStore
	}
	passages, err := json.Marshal(out.Segments)
	if err != nil {
		return errExtractionStore
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO teacher_source_documents (id,title,institution,official_url,discovery_url,file_name,document_format,file_key,sha256,size_bytes,page_count,submitted_by,submitted_at,review_status,idempotency_key,request_hash,extracted_text,passages_json) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,'pending',?,?,?,?)`, d.ID, d.Title, d.Institution, d.OfficialURL, nil, d.FileName, d.Format, d.ID, d.SHA256, d.SizeBytes, out.PageCount, d.TeacherID, d.SubmittedAt, d.IdempotencyKey, d.RequestHash, out.Text, string(passages))
	if err != nil {
		return errExtractionStore
	}
	err = extractionChanged(tx.ExecContext(ctx, `UPDATE teacher_extraction_tasks SET state='succeeded',lease_token=NULL,lease_until=NULL,updated_at=UTC_TIMESTAMP(6) WHERE id=? AND lease_token=? AND lease_until>UTC_TIMESTAMP(6)`, d.ID, l.Token))
	if err != nil {
		return err
	}
	return extractionCommit(tx)
}
func (s ExtractionStore) Fail(ctx context.Context, l repository.ExtractionLease, code string, retry bool) error {
	switch code {
	case "authorization_revoked", "invalid_metadata", "original_unavailable", "original_integrity", "extraction_failed", "invalid_extraction":
	default:
		return errExtractionStore
	}
	if s.DB == nil {
		return errExtractionStore
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return errExtractionStore
	}
	defer tx.Rollback()
	d, attempts, err := lockExtraction(ctx, tx, l)
	if err != nil {
		return err
	}
	state := "failed"
	if retry && attempts < 5 {
		state = "pending"
	}
	err = extractionChanged(tx.ExecContext(ctx, `UPDATE teacher_extraction_tasks SET state=?,failure_code=?,retry_at=DATE_ADD(UTC_TIMESTAMP(6),INTERVAL 30 SECOND),lease_token=NULL,lease_until=NULL,updated_at=UTC_TIMESTAMP(6) WHERE id=? AND lease_token=? AND lease_until>UTC_TIMESTAMP(6)`, state, code, d.ID, l.Token))
	if err != nil {
		return err
	}
	if state == "pending" {
		if _, err = tx.ExecContext(ctx, `INSERT INTO teacher_extraction_outbox(task_id,available_at) VALUES(?,DATE_ADD(UTC_TIMESTAMP(6),INTERVAL 30 SECOND)) ON DUPLICATE KEY UPDATE generation=generation+1,available_at=DATE_ADD(UTC_TIMESTAMP(6),INTERVAL 30 SECOND),dispatched_at=NULL,relay_token=NULL,relay_until=NULL`, d.ID); err != nil {
			return errExtractionStore
		}
	}
	return extractionCommit(tx)
}
