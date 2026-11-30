package service

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"group-platform/internal/repository"
)

type stubInstitutionRepo struct {
	repository.PublicInstitutionRepository
	entries []repository.PublicAdmissionEntry
}

func (s stubInstitutionRepo) ListPublicEntries(context.Context, string, string) ([]repository.PublicAdmissionEntry, bool, error) {
	return s.entries, true, nil
}

func TestUnverifiableEntriesAreRejectedWithLoggedReason(t *testing.T) {
	verified := "2026-11-14"
	repo := stubInstitutionRepo{entries: []repository.PublicAdmissionEntry{
		{ID: "ok", SourceURL: "https://example.edu/a", VerifiedAt: &verified},
		{ID: "no-verified", SourceURL: "https://example.edu/b"},
		{ID: "http", SourceURL: "http://example.edu/c", VerifiedAt: &verified},
	}}
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn})))
	defer slog.SetDefault(previous)

	directory := PublicInstitutionDirectory{Repository: repo}
	entries, err := directory.Entries(context.Background(), "20000000-0000-4000-8000-000000000004", "40000000-0000-4000-8000-000000000001")
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != "ok" {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	output := logs.String()
	if !strings.Contains(output, "no-verified") || !strings.Contains(output, "missing_verified_at") {
		t.Errorf("missing verified_at rejection not logged: %s", output)
	}
	if !strings.Contains(output, "http") || !strings.Contains(output, "non_https_source") {
		t.Errorf("non-https rejection not logged: %s", output)
	}
}
