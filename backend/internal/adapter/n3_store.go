package adapter

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"

	"group-platform/internal/repository"
)

var ErrN3NotFound = repository.ErrNotFound
var _ repository.N3Store = N3Store{}

type N3Store struct{ DB *sql.DB }

func hashToken(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func (s N3Store) CreateSession(ctx context.Context, id, token string) error {
	var active int
	if err := s.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM synthetic_accounts WHERE id=? AND active=1", id).Scan(&active); err != nil || active != 1 {
		return ErrN3NotFound
	}
	_, err := s.DB.ExecContext(ctx, "INSERT INTO synthetic_sessions(token_hash,account_id,created_at,expires_at) VALUES(?,?,UTC_TIMESTAMP(),UTC_TIMESTAMP()+INTERVAL 30 MINUTE)", hashToken(token), id)
	return err
}
func (s N3Store) ResolveSession(ctx context.Context, token string) (string, string, error) {
	var id, role string
	err := s.DB.QueryRowContext(ctx, "SELECT a.id,a.role FROM synthetic_sessions s JOIN synthetic_accounts a ON a.id=s.account_id WHERE s.token_hash=? AND s.expires_at>UTC_TIMESTAMP() AND a.active=1", hashToken(token)).Scan(&id, &role)
	return id, role, err
}
func (s N3Store) RevokeSession(ctx context.Context, token string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM synthetic_sessions WHERE token_hash=?", hashToken(token))
	return err
}
func (s N3Store) SaveProfile(ctx context.Context, owner, key, requestHash, id string, body []byte) (string, int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()
	var prior, priorHash string
	var version int
	err = tx.QueryRowContext(ctx, "SELECT id,request_hash,version_no FROM student_profiles WHERE account_id=? AND idempotency_key=?", owner, key).Scan(&prior, &priorHash, &version)
	if err == nil {
		if priorHash != requestHash {
			return "", 0, ErrIdempotencyConflict
		}
		return prior, version, tx.Commit()
	}
	if err != sql.ErrNoRows {
		return "", 0, err
	}
	var locked string
	if err = tx.QueryRowContext(ctx, "SELECT id FROM synthetic_accounts WHERE id=? FOR UPDATE", owner).Scan(&locked); err != nil {
		return "", 0, err
	}
	err = tx.QueryRowContext(ctx, "SELECT id,request_hash,version_no FROM student_profiles WHERE account_id=? AND idempotency_key=?", owner, key).Scan(&prior, &priorHash, &version)
	if err == nil {
		if priorHash != requestHash {
			return "", 0, ErrIdempotencyConflict
		}
		return prior, version, tx.Commit()
	}
	if err != sql.ErrNoRows {
		return "", 0, err
	}
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(version_no),0)+1 FROM student_profiles WHERE account_id=?", owner).Scan(&version); err != nil {
		return "", 0, err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO student_profiles(id,account_id,version_no,profile_json,idempotency_key,request_hash,created_at) VALUES(?,?,?,?,?,?,UTC_TIMESTAMP())", id, owner, version, body, key, requestHash)
	if err != nil {
		return "", 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO student_interaction_events(id,account_id,event_type,record_id,version_no,created_at) VALUES(UUID(),?,'profile_saved',?,?,UTC_TIMESTAMP(6))`, owner, id, version); err != nil {
		return "", 0, err
	}
	return id, version, tx.Commit()
}
func (s N3Store) OwnProfile(ctx context.Context, owner string) ([]byte, error) {
	var b []byte
	err := s.DB.QueryRowContext(ctx, "SELECT profile_json FROM student_profiles WHERE account_id=? ORDER BY version_no DESC LIMIT 1", owner).Scan(&b)
	if err == sql.ErrNoRows {
		return nil, ErrN3NotFound
	}
	return b, err
}

func (s N3Store) LatestOwnReport(ctx context.Context, owner string) ([]byte, error) {
	var body []byte
	err := s.DB.QueryRowContext(ctx, `SELECT report_json FROM location_reports WHERE account_id=? ORDER BY version_no DESC,id DESC LIMIT 1`, owner).Scan(&body)
	if err == sql.ErrNoRows {
		return nil, repository.ErrNotFound
	}
	return body, err
}
func (s N3Store) LatestProfile(ctx context.Context, owner string) (string, []byte, error) {
	var id string
	var b []byte
	err := s.DB.QueryRowContext(ctx, "SELECT id,profile_json FROM student_profiles WHERE account_id=? ORDER BY version_no DESC LIMIT 1", owner).Scan(&id, &b)
	if err == sql.ErrNoRows {
		return "", nil, ErrN3NotFound
	}
	return id, b, err
}
func (s N3Store) ReportByKey(ctx context.Context, owner, key string) (string, int, error) {
	var id string
	var version int
	err := s.DB.QueryRowContext(ctx, "SELECT id,version_no FROM location_reports WHERE account_id=? AND idempotency_key=?", owner, key).Scan(&id, &version)
	if err == sql.ErrNoRows {
		return "", 0, ErrN3NotFound
	}
	return id, version, err
}

// The report endpoint accepts only an empty request; key reuse always replays the first result.
// If the request gains fields, compare a hash of the request body before replaying.
func (s N3Store) SaveReport(ctx context.Context, owner, profile, key, requestHash, id string, report, evidence []byte) (string, int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()
	var prior, locked string
	var ver int
	err = tx.QueryRowContext(ctx, "SELECT id,version_no FROM location_reports WHERE account_id=? AND idempotency_key=?", owner, key).Scan(&prior, &ver)
	if err == nil {
		return prior, ver, tx.Commit()
	}
	if err != sql.ErrNoRows {
		return "", 0, err
	}
	if err = tx.QueryRowContext(ctx, "SELECT id FROM synthetic_accounts WHERE id=? FOR UPDATE", owner).Scan(&locked); err != nil {
		return "", 0, err
	}
	err = tx.QueryRowContext(ctx, "SELECT id,version_no FROM location_reports WHERE account_id=? AND idempotency_key=? FOR UPDATE", owner, key).Scan(&prior, &ver)
	if err == nil {
		return prior, ver, tx.Commit()
	}
	if err != sql.ErrNoRows {
		return "", 0, err
	}
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(version_no),0)+1 FROM location_reports WHERE account_id=?", owner).Scan(&ver); err != nil {
		return "", 0, err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO location_reports(id,account_id,profile_id,version_no,report_json,evidence_json,idempotency_key,request_hash,created_at) VALUES(?,?,?,?,?,?,?,?,UTC_TIMESTAMP())", id, owner, profile, ver, report, evidence, key, requestHash)
	if err != nil {
		return "", 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO student_interaction_events(id,account_id,event_type,record_id,version_no,created_at) VALUES(UUID(),?,'positioning_generated',?,?,UTC_TIMESTAMP(6))`, owner, id, ver); err != nil {
		return "", 0, err
	}
	return id, ver, tx.Commit()
}
func (s N3Store) OwnReport(ctx context.Context, owner, id string) ([]byte, error) {
	var b []byte
	err := s.DB.QueryRowContext(ctx, "SELECT report_json FROM location_reports WHERE account_id=? AND id=?", owner, id).Scan(&b)
	if err == sql.ErrNoRows {
		return nil, ErrN3NotFound
	}
	return b, err
}
func (s N3Store) TeacherProfiles(ctx context.Context) ([][]byte, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT JSON_OBJECT('id',p.id,'student_id',p.account_id,'version',p.version_no,'profile',p.profile_json,'submitted_at',p.created_at,'report_id',(SELECT r.id FROM location_reports r WHERE r.profile_id=p.id ORDER BY r.version_no DESC LIMIT 1)) FROM student_profiles p ORDER BY p.created_at DESC LIMIT 20")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := [][]byte{}
	for rows.Next() {
		var b []byte
		if err = rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
func (s N3Store) TeacherReport(ctx context.Context, id string) ([]byte, []byte, error) {
	var a, b []byte
	err := s.DB.QueryRowContext(ctx, "SELECT report_json,evidence_json FROM location_reports WHERE id=?", id).Scan(&a, &b)
	if err == sql.ErrNoRows {
		return nil, nil, ErrN3NotFound
	}
	return a, b, err
}

func (s N3Store) TeacherInteractions(ctx context.Context, studentID string, limit int) ([][]byte, error) {
	if limit < 1 || limit > 100 {
		return nil, repository.ErrNotFound
	}
	query := `SELECT JSON_OBJECT('student_id',account_id,'event_type',event_type,'record_id',record_id,'version',version_no,'result_count',result_count,'created_at',created_at) FROM student_interaction_events ORDER BY created_at DESC,id DESC LIMIT ?`
	args := []any{limit}
	if studentID != "" {
		query = `SELECT JSON_OBJECT('student_id',account_id,'event_type',event_type,'record_id',record_id,'version',version_no,'result_count',result_count,'created_at',created_at) FROM student_interaction_events WHERE account_id=? ORDER BY created_at DESC,id DESC LIMIT ?`
		args = []any{studentID, limit}
	}
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([][]byte, 0, limit)
	for rows.Next() {
		var body []byte
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		items = append(items, body)
	}
	return items, rows.Err()
}
func (s N3Store) DeleteAccount(ctx context.Context, id string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM synthetic_accounts WHERE id=? AND role='student'", id)
	if err != nil {
		return err
	}
	return nil
}

var ErrIdempotencyConflict = repository.ErrIdempotencyConflict
