package service

import (
	"context"
	"testing"
	"time"

	"group-platform/internal/repository"
)

type auditTestStore struct {
	repository.N3Store
	events  []repository.AuditEvent
	got     repository.AuditFilter
	gotCap  int
	called  bool
	failing bool
}

func (s *auditTestStore) RecordAudit(context.Context, repository.AuditEvent) error { return nil }

func (s *auditTestStore) TeacherAuditEvents(_ context.Context, filter repository.AuditFilter, limit int) ([]repository.AuditEvent, error) {
	s.called = true
	s.got = filter
	s.gotCap = limit
	if s.failing {
		return nil, repository.ErrNotFound
	}
	return s.events, nil
}

func TestTeacherAuditEventsDefaultsAndClampsLimit(t *testing.T) {
	store := &auditTestStore{events: []repository.AuditEvent{{
		ID: "evt-1", RequestID: "req-1", Actor: "a2c1005a131fa3aadd2335ab41ebbe4c", ActorRole: "teacher",
		Action: "get", Target: "/api/v1/teacher/{id}", Result: "success", Status: 200, DurationMS: 3,
		CreatedAt: time.Date(2026, 12, 5, 3, 0, 0, 0, time.UTC),
	}}}
	n := N3{Store: store}
	rows, err := n.TeacherAuditEvents(context.Background(), repository.AuditFilter{}, 0)
	if err != nil {
		t.Fatalf("audit query: %v", err)
	}
	if store.gotCap != auditEventDefaultLimit {
		t.Fatalf("default limit = %d, want %d", store.gotCap, auditEventDefaultLimit)
	}
	if len(rows) != 1 || rows[0].CreatedAt != "2026-12-05T03:00:00Z" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	if _, err = n.TeacherAuditEvents(context.Background(), repository.AuditFilter{}, 9999); err != nil {
		t.Fatalf("clamped query: %v", err)
	}
	if store.gotCap != auditEventMaxLimit {
		t.Fatalf("clamped limit = %d, want %d", store.gotCap, auditEventMaxLimit)
	}
}

func TestTeacherAuditEventsValidatesResultFilter(t *testing.T) {
	store := &auditTestStore{}
	n := N3{Store: store}
	if _, err := n.TeacherAuditEvents(context.Background(), repository.AuditFilter{Result: "done"}, 10); err == nil {
		t.Fatal("expected invalid result filter to be rejected")
	}
	if store.called {
		t.Fatal("store must not be queried with an invalid filter")
	}
	if _, err := n.TeacherAuditEvents(context.Background(), repository.AuditFilter{Result: "denied"}, 10); err != nil {
		t.Fatalf("valid result filter: %v", err)
	}
	if store.got.Result != "denied" {
		t.Fatalf("filter not forwarded: %+v", store.got)
	}
}

func TestTeacherAuditEventsRequiresStore(t *testing.T) {
	n := N3{}
	if _, err := n.TeacherAuditEvents(context.Background(), repository.AuditFilter{}, 10); err == nil {
		t.Fatal("expected missing audit store to fail")
	}
}

// Production wraps the MySQL adapter in AccountSessionStore; the audit query
// must survive that wrapper instead of failing the store type assertion.
func TestAccountSessionStoreForwardsAuditEvents(t *testing.T) {
	store := AccountSessionStore{N3Store: &auditTestStore{events: []repository.AuditEvent{{
		ID: "evt-1", Actor: "demo02", Action: "get", Target: "/api/v1/teacher/{id}", Result: "success", Status: 200,
		CreatedAt: time.Date(2026, 12, 5, 3, 0, 0, 0, time.UTC),
	}}}}
	n := N3{Store: store}
	rows, err := n.TeacherAuditEvents(context.Background(), repository.AuditFilter{}, 10)
	if err != nil {
		t.Fatalf("audit through AccountSessionStore: %v", err)
	}
	if len(rows) != 1 || rows[0].Actor != "demo02" {
		t.Fatalf("unexpected rows: %+v", rows)
	}
}
