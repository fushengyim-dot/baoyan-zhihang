package adapter

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"group-platform/internal/repository"
)

var _ repository.StudentVolunteerPlanStore = N3Store{}

func (s N3Store) SaveVolunteerPlan(ctx context.Context, owner, key, requestHash, id string, body []byte) (string, int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()

	var prior, priorHash string
	var version int
	err = tx.QueryRowContext(ctx, `SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`, owner, key).Scan(&prior, &priorHash, &version)
	if err == nil {
		if priorHash != requestHash {
			return "", 0, repository.ErrIdempotencyConflict
		}
		return prior, version, tx.Commit()
	}
	if err != sql.ErrNoRows {
		return "", 0, err
	}
	var locked string
	if err = tx.QueryRowContext(ctx, `SELECT id FROM synthetic_accounts WHERE id=? AND role='student' FOR UPDATE`, owner).Scan(&locked); err != nil {
		if err == sql.ErrNoRows {
			return "", 0, repository.ErrNotFound
		}
		return "", 0, err
	}
	err = tx.QueryRowContext(ctx, `SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`, owner, key).Scan(&prior, &priorHash, &version)
	if err == nil {
		if priorHash != requestHash {
			return "", 0, repository.ErrIdempotencyConflict
		}
		return prior, version, tx.Commit()
	}
	if err != sql.ErrNoRows {
		return "", 0, err
	}
	var latestID string
	var latestCreated time.Time
	if err = tx.QueryRowContext(ctx, `SELECT id,created_at FROM student_volunteer_plans WHERE account_id=? ORDER BY version_no DESC LIMIT 1`, owner).Scan(&latestID, &latestCreated); err == nil {
		if until := latestCreated.Add(48 * time.Hour); time.Now().Before(until) {
			return "", 0, repository.VolunteerPlanLockedError{Until: until}
		}
	} else if err != sql.ErrNoRows {
		return "", 0, err
	}
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version_no),0)+1 FROM student_volunteer_plans WHERE account_id=?`, owner).Scan(&version); err != nil {
		return "", 0, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO student_volunteer_plans(id,account_id,version_no,plan_json,idempotency_key,request_hash,created_at) VALUES(?,?,?,?,?,?,UTC_TIMESTAMP(6))`, id, owner, version, body, key, requestHash)
	if err != nil {
		return "", 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO student_interaction_events(id,account_id,event_type,record_id,version_no,created_at) VALUES(UUID(),?,'volunteer_plan_saved',?,?,UTC_TIMESTAMP(6))`, owner, id, version); err != nil {
		return "", 0, err
	}
	return id, version, tx.Commit()
}

// UpdateVolunteerSystem serializes each official-application action with the
// account row lock. Unlike the legacy whole-plan save, locks live on choices.
func (s N3Store) UpdateVolunteerSystem(ctx context.Context, owner, key, requestHash, id string, apply func([]byte) ([]byte, error)) (string, int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()
	var prior, priorHash string
	var version int
	err = tx.QueryRowContext(ctx, `SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`, owner, key).Scan(&prior, &priorHash, &version)
	if err == nil {
		if priorHash != requestHash {
			return "", 0, repository.ErrIdempotencyConflict
		}
		return prior, version, tx.Commit()
	}
	if err != sql.ErrNoRows {
		return "", 0, err
	}
	var locked string
	if err = tx.QueryRowContext(ctx, `SELECT id FROM synthetic_accounts WHERE id=? AND role='student' FOR UPDATE`, owner).Scan(&locked); err != nil {
		if err == sql.ErrNoRows {
			return "", 0, repository.ErrNotFound
		}
		return "", 0, err
	}
	err = tx.QueryRowContext(ctx, `SELECT id,request_hash,version_no FROM student_volunteer_plans WHERE account_id=? AND idempotency_key=?`, owner, key).Scan(&prior, &priorHash, &version)
	if err == nil {
		if priorHash != requestHash {
			return "", 0, repository.ErrIdempotencyConflict
		}
		return prior, version, tx.Commit()
	}
	if err != sql.ErrNoRows {
		return "", 0, err
	}
	var current []byte
	err = tx.QueryRowContext(ctx, `SELECT plan_json FROM student_volunteer_plans WHERE account_id=? ORDER BY version_no DESC LIMIT 1`, owner).Scan(&current)
	if err != nil && err != sql.ErrNoRows {
		return "", 0, err
	}
	body, err := apply(current)
	if err != nil {
		return "", 0, err
	}
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version_no),0)+1 FROM student_volunteer_plans WHERE account_id=?`, owner).Scan(&version); err != nil {
		return "", 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO student_volunteer_plans(id,account_id,version_no,plan_json,idempotency_key,request_hash,created_at) VALUES(?,?,?,?,?,?,UTC_TIMESTAMP(6))`, id, owner, version, body, key, requestHash); err != nil {
		return "", 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO student_interaction_events(id,account_id,event_type,record_id,version_no,created_at) VALUES(UUID(),?,'volunteer_simulation_action',?,?,UTC_TIMESTAMP(6))`, owner, id, version); err != nil {
		return "", 0, err
	}
	return id, version, tx.Commit()
}

func (s N3Store) OwnVolunteerPlan(ctx context.Context, owner string) ([]byte, error) {
	var body []byte
	err := s.DB.QueryRowContext(ctx, `SELECT plan_json FROM student_volunteer_plans WHERE account_id=? ORDER BY version_no DESC LIMIT 1`, owner).Scan(&body)
	if err == sql.ErrNoRows {
		return nil, repository.ErrNotFound
	}
	return body, err
}

func (s N3Store) TeacherVolunteerPlans(ctx context.Context, limit int) ([][]byte, error) {
	if limit < 1 || limit > 20 {
		return nil, repository.ErrNotFound
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT p.account_id,p.version_no,p.plan_json FROM student_volunteer_plans p JOIN (SELECT account_id,MAX(version_no) AS version_no FROM student_volunteer_plans GROUP BY account_id) latest ON latest.account_id=p.account_id AND latest.version_no=p.version_no ORDER BY p.created_at DESC,p.account_id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([][]byte, 0, limit)
	for rows.Next() {
		var accountID string
		var version int
		var plan []byte
		if err := rows.Scan(&accountID, &version, &plan); err != nil {
			return nil, err
		}
		item, err := json.Marshal(map[string]any{"student_id": accountID, "version": version, "plan": json.RawMessage(plan)})
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
