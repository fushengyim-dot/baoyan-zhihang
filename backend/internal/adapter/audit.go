package adapter

import (
	"context"
	"strings"

	"group-platform/internal/repository"
)

const auditEventInsert = `INSERT INTO audit_events(id,request_id,actor,actor_role,action,target,result,status,skill,tokens,duration_ms,created_at) VALUES(UUID(),?,?,?,?,?,?,?,?,?,?,UTC_TIMESTAMP(6))`

const auditEventSelect = `SELECT id,request_id,actor,actor_role,action,target,result,status,skill,tokens,duration_ms,created_at FROM audit_events`

// RecordAudit appends one audit line. Callers treat failures as non-fatal: the
// request itself must not fail because the audit table is unavailable.
func (s N3Store) RecordAudit(ctx context.Context, event repository.AuditEvent) error {
	_, err := s.DB.ExecContext(ctx, auditEventInsert,
		event.RequestID, event.Actor, event.ActorRole, event.Action, event.Target,
		event.Result, event.Status, event.Skill, event.Tokens, event.DurationMS)
	return err
}

// TeacherAuditEvents reads the newest audit lines, optionally filtered by actor,
// result or target substring. The caller caps limit.
func (s N3Store) TeacherAuditEvents(ctx context.Context, filter repository.AuditFilter, limit int) ([]repository.AuditEvent, error) {
	if limit < 1 || limit > 200 {
		return nil, repository.ErrNotFound
	}
	where := make([]string, 0, 3)
	args := make([]any, 0, 4)
	if actor := strings.TrimSpace(filter.Actor); actor != "" {
		where = append(where, "actor LIKE ?")
		args = append(args, "%"+actor+"%")
	}
	if result := strings.TrimSpace(filter.Result); result != "" {
		where = append(where, "result = ?")
		args = append(args, result)
	}
	if target := strings.TrimSpace(filter.Target); target != "" {
		where = append(where, "target LIKE ?")
		args = append(args, "%"+target+"%")
	}
	query := auditEventSelect
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY created_at DESC,id LIMIT ?"
	args = append(args, limit)
	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := make([]repository.AuditEvent, 0, limit)
	for rows.Next() {
		var item repository.AuditEvent
		if scanErr := rows.Scan(&item.ID, &item.RequestID, &item.Actor, &item.ActorRole, &item.Action, &item.Target,
			&item.Result, &item.Status, &item.Skill, &item.Tokens, &item.DurationMS, &item.CreatedAt); scanErr != nil {
			return nil, scanErr
		}
		events = append(events, item)
	}
	return events, rows.Err()
}

var _ repository.AuditStore = N3Store{}
