package service

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"sync"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"group-platform/internal/repository"
)

var ErrPositioningUnavailable = errors.New("positioning unavailable")
var ErrPositioningForbidden = errors.New("positioning forbidden")

const maxPositioningToolResults = 20
const maxPositioningToolBytes = 64 * 1024
const maxPositioningProfileBytes = 16 * 1024

type positioningProfileToolOutput struct {
	ID      string       `json:"id"`
	Profile ProfileInput `json:"profile"`
}

type positioningCatalogToolOutput struct {
	Items []repository.CatalogRecord `json:"items"`
}

type positioningCatalogToolInput struct {
	Kind string `json:"kind" jsonschema:"catalog kind: institution, program, or mentor; empty means all"`
}

type positioningEvidenceToolOutput struct {
	Items []PositioningEvidence `json:"items"`
}

// RunMCP creates a new, in-process MCP session for one authenticated student
// positioning request. The actor is bound in server closures, never accepted
// as a tool argument, and no session or result survives this call.
func (a PositioningAgent) RunMCP(ctx context.Context, actor, role string, store repository.N3Store, catalog repository.PositioningCatalogSearch) (PositioningAgentResult, error) {
	if actor == "" || role != "student" {
		return PositioningAgentResult{}, ErrPositioningForbidden
	}
	if store == nil || catalog == nil || len(a.Skills) == 0 {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "course-platform-positioning", Version: "1"}, nil)
	var snapshotMu sync.RWMutex
	var snapshot *positioningProfileToolOutput

	mcp.AddTool[struct{}, positioningProfileToolOutput](server, &mcp.Tool{
		Name: "get_own_profile", Description: "Read the current authenticated student's latest positioning profile.",
	}, func(callCtx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, positioningProfileToolOutput, error) {
		id, body, err := store.LatestProfile(callCtx, actor)
		if err != nil || len(body) == 0 || len(body) > maxPositioningProfileBytes {
			return nil, positioningProfileToolOutput{}, ErrPositioningUnavailable
		}
		var profile ProfileInput
		if json.Unmarshal(body, &profile) != nil || !profile.Validate() || id == "" {
			return nil, positioningProfileToolOutput{}, ErrPositioningUnavailable
		}
		out := positioningProfileToolOutput{ID: id, Profile: profile}
		snapshotMu.Lock()
		snapshot = &out
		snapshotMu.Unlock()
		return nil, out, nil
	})

	mcp.AddTool[positioningCatalogToolInput, positioningCatalogToolOutput](server, &mcp.Tool{
		Name: "search_published_catalog", Description: "Search published institution, program, and mentor records for the current student's major.",
	}, func(callCtx context.Context, _ *mcp.CallToolRequest, input positioningCatalogToolInput) (*mcp.CallToolResult, positioningCatalogToolOutput, error) {
		if input.Kind != "" && input.Kind != "institution" && input.Kind != "program" && input.Kind != "mentor" {
			return nil, positioningCatalogToolOutput{}, ErrPositioningUnavailable
		}
		profile := currentPositioningProfile(&snapshotMu, &snapshot)
		if profile == nil {
			return nil, positioningCatalogToolOutput{}, ErrPositioningUnavailable
		}
		items, err := catalog.SearchPublishedCatalog(callCtx, profile.Profile.Major, input.Kind, maxPositioningToolResults)
		if err != nil || !validPositioningCatalog(items) || !withinPositioningToolLimit(items) {
			return nil, positioningCatalogToolOutput{}, ErrPositioningUnavailable
		}
		return nil, positioningCatalogToolOutput{Items: items}, nil
	})

	mcp.AddTool[struct{}, positioningEvidenceToolOutput](server, &mcp.Tool{
		Name: "get_approved_positioning_evidence", Description: "Read approved positioning evidence applicable to the current student's major.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, positioningEvidenceToolOutput, error) {
		profile := currentPositioningProfile(&snapshotMu, &snapshot)
		if profile == nil {
			return nil, positioningEvidenceToolOutput{}, ErrPositioningUnavailable
		}
		items := make([]PositioningEvidence, 0)
		for _, fixture := range approvedN3Knowledge {
			if fixture.Status != "approved" {
				continue
			}
			for _, major := range fixture.Majors {
				if profile.Profile.Major == major {
					items = append(items, PositioningEvidence{
						KnowledgeID: fixture.ID, KnowledgeVersion: fixture.Version,
						Excerpt: fixture.Excerpt, Locator: fixture.Locator,
						SourceType: "synthetic_fixture", Synthetic: true,
					})
					break
				}
			}
		}
		if len(items) > maxPositioningToolResults || !validPositioningEvidence(items) || !withinPositioningToolLimit(items) {
			return nil, positioningEvidenceToolOutput{}, ErrPositioningUnavailable
		}
		return nil, positioningEvidenceToolOutput{Items: items}, nil
	})

	left, right := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, left, nil)
	if err != nil {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "course-platform-positioning-agent", Version: "1"}, nil)
	clientSession, err := client.Connect(ctx, right, nil)
	if err != nil {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}
	defer clientSession.Close()

	listed, err := clientSession.ListTools(ctx, nil)
	if err != nil || !positioningToolAllowlist(listed) {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}
	profile, err := callPositioningTool[positioningProfileToolOutput](ctx, clientSession, "get_own_profile", nil)
	if err != nil || !profile.Profile.Validate() || profile.ID == "" {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}
	catalogResult, err := callPositioningTool[positioningCatalogToolOutput](ctx, clientSession, "search_published_catalog", map[string]any{"kind": ""})
	if err != nil || !validPositioningCatalog(catalogResult.Items) || !withinPositioningToolLimit(catalogResult.Items) {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}
	evidenceResult, err := callPositioningTool[positioningEvidenceToolOutput](ctx, clientSession, "get_approved_positioning_evidence", nil)
	if err != nil || !validPositioningEvidence(evidenceResult.Items) || !withinPositioningToolLimit(evidenceResult.Items) {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}
	result, err := a.Run(ctx, profile.Profile, evidenceResult.Items)
	if err != nil {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}
	result.ProfileID = profile.ID
	result.ProfilePayload, err = json.Marshal(profile.Profile)
	if err != nil {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}
	for _, item := range catalogResult.Items {
		result.Evidence = append(result.Evidence, PositioningEvidence{
			KnowledgeID: item.ID, KnowledgeVersion: jsonNumber(item.Version),
			Excerpt: item.Summary, Locator: item.SourceTitle,
			SourceType: item.SourceType,
		})
	}
	if len(result.Evidence) > maxPositioningToolResults*2 || !withinPositioningToolLimit(result.Evidence) {
		return PositioningAgentResult{}, ErrPositioningUnavailable
	}
	return result, nil
}

func currentPositioningProfile(mu *sync.RWMutex, value **positioningProfileToolOutput) *positioningProfileToolOutput {
	mu.RLock()
	defer mu.RUnlock()
	if *value == nil {
		return nil
	}
	copy := **value
	return &copy
}

func positioningToolAllowlist(result *mcp.ListToolsResult) bool {
	if result == nil || len(result.Tools) != 3 {
		return false
	}
	names := make([]string, 0, len(result.Tools))
	for _, tool := range result.Tools {
		if tool == nil {
			return false
		}
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	want := []string{"get_approved_positioning_evidence", "get_own_profile", "search_published_catalog"}
	for i := range want {
		if names[i] != want[i] {
			return false
		}
	}
	return true
}

func callPositioningTool[T any](ctx context.Context, session *mcp.ClientSession, name string, arguments any) (T, error) {
	var out T
	if arguments == nil {
		arguments = map[string]any{}
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil || result == nil || result.IsError || result.StructuredContent == nil {
		return out, ErrPositioningUnavailable
	}
	body, err := json.Marshal(result.StructuredContent)
	if err != nil || json.Unmarshal(body, &out) != nil {
		return out, ErrPositioningUnavailable
	}
	return out, nil
}

func validPositioningCatalog(items []repository.CatalogRecord) bool {
	if len(items) > maxPositioningToolResults {
		return false
	}
	for _, item := range items {
		if item.Status != "published" || item.SourceType == "internal_dataset" || item.ID == "" || item.Version < 1 {
			return false
		}
		input := repository.CatalogInput{
			Kind: item.Kind, Institution: item.Institution, College: item.College,
			Name: item.Name, Summary: item.Summary, SourceType: item.SourceType,
			SourceTitle: item.SourceTitle, SourceURL: item.SourceURL, SourceDate: item.SourceDate,
		}
		if !validCatalogInput(input) || utf8.RuneCountInString(item.ID) > 80 {
			return false
		}
	}
	return true
}

func validPositioningEvidence(items []PositioningEvidence) bool {
	if len(items) > maxPositioningToolResults {
		return false
	}
	for _, item := range items {
		if utf8.RuneCountInString(item.KnowledgeID) < 1 || utf8.RuneCountInString(item.KnowledgeID) > 120 ||
			utf8.RuneCountInString(item.KnowledgeVersion) < 1 || utf8.RuneCountInString(item.KnowledgeVersion) > 32 ||
			utf8.RuneCountInString(item.Excerpt) > 2000 || utf8.RuneCountInString(item.Locator) > 200 ||
			utf8.RuneCountInString(item.SourceType) < 1 || utf8.RuneCountInString(item.SourceType) > 32 {
			return false
		}
	}
	return true
}

func withinPositioningToolLimit(value any) bool {
	body, err := json.Marshal(value)
	return err == nil && len(body) <= maxPositioningToolBytes
}

func jsonNumber(value int) string { return strconv.Itoa(value) }
