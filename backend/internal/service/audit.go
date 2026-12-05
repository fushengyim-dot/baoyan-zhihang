package service

import (
	"context"
	"errors"
	"strings"

	"group-platform/internal/repository"
)

const (
	auditEventDefaultLimit = 100
	auditEventMaxLimit     = 200
)

var ErrAuditInvalidFilter = errors.New("invalid audit filter")

var auditResultValues = map[string]bool{"success": true, "denied": true, "rejected": true, "failed": true}

// AuditEventRow is one audit line as the teacher console shows it.
type AuditEventRow struct {
	ID         string `json:"id"`
	RequestID  string `json:"request_id"`
	Actor      string `json:"actor"`
	ActorRole  string `json:"actor_role"`
	Action     string `json:"action"`
	Target     string `json:"target"`
	Result     string `json:"result"`
	Status     int    `json:"status"`
	Skill      string `json:"skill"`
	Tokens     string `json:"tokens"`
	DurationMS int64  `json:"duration_ms"`
	CreatedAt  string `json:"created_at"`
}

// TeacherAuditEvents returns the newest audit lines for the teacher console.
func (n N3) TeacherAuditEvents(ctx context.Context, filter repository.AuditFilter, limit int) ([]AuditEventRow, error) {
	store, ok := n.Store.(repository.AuditStore)
	if !ok {
		return nil, errors.New("audit store unavailable")
	}
	if limit < 1 {
		limit = auditEventDefaultLimit
	}
	if limit > auditEventMaxLimit {
		limit = auditEventMaxLimit
	}
	filter.Actor = clampAuditText(filter.Actor, 64)
	filter.Target = clampAuditText(filter.Target, 120)
	filter.Result = strings.TrimSpace(filter.Result)
	if filter.Result != "" && !auditResultValues[filter.Result] {
		return nil, ErrAuditInvalidFilter
	}
	events, err := store.TeacherAuditEvents(ctx, filter, limit)
	if err != nil {
		return nil, err
	}
	rows := make([]AuditEventRow, 0, len(events))
	for _, item := range events {
		rows = append(rows, AuditEventRow{
			ID: item.ID, RequestID: item.RequestID, Actor: item.Actor, ActorRole: item.ActorRole,
			Action: item.Action, Target: item.Target, Result: item.Result, Status: item.Status,
			Skill: item.Skill, Tokens: item.Tokens, DurationMS: item.DurationMS,
			CreatedAt: item.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}
	return rows, nil
}

func clampAuditText(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) <= max {
		return value
	}
	return value[:max]
}
