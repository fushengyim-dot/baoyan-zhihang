package service

import (
	"context"
	"strings"
	"testing"
)

func TestPositioningAgentRunsVersionedSyntheticSkill(t *testing.T) {
	profile := ProfileInput{Major: "计算机"}
	evidence := []PositioningEvidence{{KnowledgeID: "fixture-computing-v1", KnowledgeVersion: "1", Excerpt: "虚构审核条目", Locator: "方向准备/课程与项目", SourceType: "synthetic_fixture", Synthetic: true}}
	result, err := (PositioningAgent{Skills: []PositioningSkill{SyntheticBackgroundSkill{}}}).Run(context.Background(), profile, evidence)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "supported" || result.SkillVersions["background-evidence"] != "1" || len(result.Evidence) != 1 {
		t.Fatalf("unexpected positioning result: %+v", result)
	}
	if result.Evidence[0].KnowledgeID != "fixture-computing-v1" || !strings.Contains(result.Evidence[0].Excerpt, "虚构") {
		t.Fatalf("synthetic evidence provenance missing: %+v", result.Evidence)
	}
}

func TestPositioningAgentKeepsStudentFacingFallbackBroad(t *testing.T) {
	result, err := (PositioningAgent{Skills: []PositioningSkill{SyntheticBackgroundSkill{}}}).Run(context.Background(), ProfileInput{Major: "材料"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(result.Summary, "依据不足") || strings.Contains(result.Summary, "insufficient_basis") {
		t.Fatalf("internal evidence status leaked into student summary: %+v", result)
	}
	if result.Status != "insufficient_basis" || len(result.Evidence) != 0 {
		t.Fatalf("teacher diagnostics should retain the evidence state: %+v", result)
	}
}

func TestPositioningAgentRequiresRegisteredSkill(t *testing.T) {
	if _, err := (PositioningAgent{}).Run(context.Background(), ProfileInput{}, nil); err == nil {
		t.Fatal("agent accepted an empty Skill set")
	}
}
