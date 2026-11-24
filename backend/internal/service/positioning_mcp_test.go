package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"group-platform/internal/repository"
)

type positioningMCPProfile struct {
	id      string
	profile ProfileInput
}

type positioningMCPStore struct {
	repository.N3Store
	mu       sync.Mutex
	profiles map[string]positioningMCPProfile
	owners   []string
}

func (s *positioningMCPStore) LatestProfile(_ context.Context, owner string) (string, []byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.owners = append(s.owners, owner)
	entry, ok := s.profiles[owner]
	if !ok {
		return "", nil, repository.ErrNotFound
	}
	body, err := json.Marshal(entry.profile)
	return entry.id, body, err
}

type positioningMCPCatalog struct {
	mu      sync.Mutex
	queries []string
	items   []repository.CatalogRecord
	err     error
}

func (s *positioningMCPCatalog) SearchPublishedCatalog(_ context.Context, query, kind string, limit int) ([]repository.CatalogRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queries = append(s.queries, query+"/"+kind)
	if limit != maxPositioningToolResults {
		return nil, errors.New("unexpected result bound")
	}
	return append([]repository.CatalogRecord(nil), s.items...), s.err
}

func TestPositioningMCPBindsEachInMemorySessionToCurrentStudent(t *testing.T) {
	store := &positioningMCPStore{profiles: map[string]positioningMCPProfile{
		"student-a": {id: "profile-a", profile: ProfileInput{Institution: "甲校", Grade: 3, Major: "计算机", Summary: "合成概况"}},
		"student-b": {id: "profile-b", profile: ProfileInput{Institution: "乙校", Grade: 4, Major: "材料科学", Summary: "合成概况"}},
	}}
	catalog := &positioningMCPCatalog{items: []repository.CatalogRecord{{ID: "00000000-0000-4000-8000-000000000001", Kind: "program", Institution: "示例大学", Name: "计算机", Summary: "已发布目录摘要", Version: 2, Status: "published", SourceType: "official", SourceTitle: "官方目录", SourceURL: "https://example.org/catalog"}}}
	agent := PositioningAgent{Skills: []PositioningSkill{SyntheticBackgroundSkill{}}}

	first, err := agent.RunMCP(context.Background(), "student-a", "student", store, catalog)
	if err != nil || first.ProfileID != "profile-a" || len(first.Evidence) != 2 {
		t.Fatalf("first result=%+v err=%v", first, err)
	}
	if len(first.Evidence) != 2 || first.Evidence[0].SourceType != "synthetic_fixture" || !first.Evidence[0].Synthetic {
		t.Fatalf("synthetic provenance lost: %+v", first.Evidence)
	}
	second, err := agent.RunMCP(context.Background(), "student-b", "student", store, catalog)
	if err != nil || second.ProfileID != "profile-b" || len(second.Evidence) != 1 {
		t.Fatalf("second result=%+v err=%v", second, err)
	}
	if len(store.owners) != 2 || store.owners[0] != "student-a" || store.owners[1] != "student-b" {
		t.Fatalf("tool actor binding=%v", store.owners)
	}
	if len(catalog.queries) != 2 || catalog.queries[0] != "计算机/" || catalog.queries[1] != "材料科学/" {
		t.Fatalf("catalog queries=%v", catalog.queries)
	}
}

func TestPositioningMCPRejectsTeacherAndMissingCatalog(t *testing.T) {
	store := &positioningMCPStore{profiles: map[string]positioningMCPProfile{}}
	agent := PositioningAgent{Skills: []PositioningSkill{SyntheticBackgroundSkill{}}}
	if _, err := agent.RunMCP(context.Background(), "teacher-1", "teacher", store, &positioningMCPCatalog{}); !errors.Is(err, ErrPositioningForbidden) {
		t.Fatalf("teacher role error=%v", err)
	}
	if len(store.owners) != 0 {
		t.Fatalf("forbidden role accessed profile store: %v", store.owners)
	}
	if _, err := agent.RunMCP(context.Background(), "student-1", "student", store, nil); !errors.Is(err, ErrPositioningUnavailable) {
		t.Fatalf("missing catalog error=%v", err)
	}
}

func TestPositioningMCPRejectsInternalOrOversizedCatalogData(t *testing.T) {
	valid := repository.CatalogRecord{
		ID: "00000000-0000-4000-8000-000000000001", Kind: "program", Institution: "示例大学",
		Name: "计算机", Summary: "公开目录摘要", SourceType: "official", SourceTitle: "官方目录",
		SourceURL: "https://example.org/catalog", Status: "published", Version: 1,
	}
	for _, tc := range []struct {
		name string
		item repository.CatalogRecord
	}{
		{name: "internal dataset", item: func() repository.CatalogRecord {
			r := valid
			r.SourceType = "internal_dataset"
			r.SourceURL = ""
			return r
		}()},
		{name: "oversized summary", item: func() repository.CatalogRecord { r := valid; r.Summary = strings.Repeat("长", 2001); return r }()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &positioningMCPStore{profiles: map[string]positioningMCPProfile{
				"student-1": {id: "profile-1", profile: ProfileInput{Institution: "示例大学", Grade: 3, Major: "计算机", Summary: "合成概况"}},
			}}
			catalog := &positioningMCPCatalog{items: []repository.CatalogRecord{tc.item}}
			agent := PositioningAgent{Skills: []PositioningSkill{SyntheticBackgroundSkill{}}}
			if _, err := agent.RunMCP(context.Background(), "student-1", "student", store, catalog); !errors.Is(err, ErrPositioningUnavailable) {
				t.Fatalf("invalid catalog result error=%v", err)
			}
		})
	}
}

func TestPositioningMCPRejectsUnexpectedToolRegistry(t *testing.T) {
	allowed := &mcp.ListToolsResult{Tools: []*mcp.Tool{
		{Name: "get_own_profile"},
		{Name: "search_published_catalog"},
		{Name: "get_approved_positioning_evidence"},
	}}
	if !positioningToolAllowlist(allowed) {
		t.Fatal("registered tools were not accepted")
	}
	allowed.Tools = append(allowed.Tools, &mcp.Tool{Name: "publish_record"})
	if positioningToolAllowlist(allowed) {
		t.Fatal("unexpected mutation tool was accepted")
	}
}

func TestPositioningMCPReturnsBoundedFailureAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	store := &positioningMCPStore{profiles: map[string]positioningMCPProfile{}}
	catalog := &positioningMCPCatalog{}
	agent := PositioningAgent{Skills: []PositioningSkill{SyntheticBackgroundSkill{}}}
	if _, err := agent.RunMCP(ctx, "student-1", "student", store, catalog); !errors.Is(err, ErrPositioningUnavailable) {
		t.Fatalf("cancelled request error=%v", err)
	}
	if len(store.owners) != 0 || len(catalog.queries) != 0 {
		t.Fatal("cancelled run reached profile or catalog data")
	}
}
