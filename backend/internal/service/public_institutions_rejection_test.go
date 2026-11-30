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
	entries      []repository.PublicAdmissionEntry
	institutions []repository.PublicInstitution
}

func (s stubInstitutionRepo) ListPublicInstitutions(context.Context) ([]repository.PublicInstitution, error) {
	return s.institutions, nil
}

func (s stubInstitutionRepo) ListPublicEntries(context.Context, string, string) ([]repository.PublicAdmissionEntry, bool, error) {
	return s.entries, true, nil
}

func TestListInstitutionsReportsCollegeCountFromDirectory(t *testing.T) {
	institutions := []repository.PublicInstitution{
		{ID: "dir", Name: "有目录", Colleges: []string{"A", "B"}, CollegeDirectory: []repository.PublicCollege{{ID: "c1"}, {ID: "c2"}}},
		{ID: "legacy", Name: "仅名称数组", Colleges: []string{"C"}},
	}
	repo := stubInstitutionRepo{institutions: institutions}
	directory := PublicInstitutionDirectory{Repository: repo}

	out, err := directory.List(context.Background())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if out[0].CollegeCount != 2 {
		t.Errorf("directory college count = %d, want 2", out[0].CollegeCount)
	}
	if out[1].CollegeCount != 1 {
		t.Errorf("legacy college count = %d, want 1", out[1].CollegeCount)
	}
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
