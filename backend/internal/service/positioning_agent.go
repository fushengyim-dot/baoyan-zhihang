package service

import (
	"context"
	"errors"
)

// PositioningSkill is a versioned, bounded analysis step used only by the
// positioning flow. Implementations must return evidence references rather
// than inventing institution requirements or outcomes.
type PositioningSkill interface {
	Name() string
	Version() string
	Run(context.Context, ProfileInput, []PositioningEvidence) (PositioningSkillResult, error)
}

type PositioningEvidence struct {
	KnowledgeID      string `json:"knowledge_id"`
	KnowledgeVersion string `json:"knowledge_version"`
	Excerpt          string `json:"excerpt"`
	Locator          string `json:"locator"`
	SourceType       string `json:"source_type"`
	Synthetic        bool   `json:"synthetic"`
}

type PositioningSkillResult struct {
	Status   string                `json:"status"`
	Summary  string                `json:"summary"`
	Evidence []PositioningEvidence `json:"evidence"`
}

type PositioningAgentResult struct {
	ProfileID      string                `json:"profile_id,omitempty"`
	ProfilePayload []byte                `json:"-"`
	Status         string                `json:"status"`
	Summary        string                `json:"summary"`
	Evidence       []PositioningEvidence `json:"evidence"`
	SkillVersions  map[string]string     `json:"skill_versions"`
}

// PositioningAgent coordinates local Skills. External model calls and
// network tools are intentionally absent until their configuration and
// authorization contracts are approved.
type PositioningAgent struct {
	Skills []PositioningSkill
}

func (a PositioningAgent) Run(ctx context.Context, profile ProfileInput, evidence []PositioningEvidence) (PositioningAgentResult, error) {
	if len(a.Skills) == 0 {
		return PositioningAgentResult{}, errors.New("positioning skills unavailable")
	}
	result := PositioningAgentResult{
		Status:        "insufficient_basis",
		Summary:       "已生成大体区间参考，请结合个人情况、项目最新要求和教师建议综合判断。",
		Evidence:      []PositioningEvidence{},
		SkillVersions: map[string]string{},
	}
	for _, skill := range a.Skills {
		if skill == nil || skill.Name() == "" || skill.Version() == "" {
			return PositioningAgentResult{}, errors.New("invalid positioning skill")
		}
		step, err := skill.Run(ctx, profile, evidence)
		if err != nil {
			return PositioningAgentResult{}, err
		}
		result.SkillVersions[skill.Name()] = skill.Version()
		if step.Status == "supported" {
			result.Status = step.Status
			result.Summary = step.Summary
		}
		result.Evidence = append(result.Evidence, step.Evidence...)
	}
	return result, nil
}

// SyntheticBackgroundSkill consumes only the approved, explicitly fictional
// fixture evidence returned by the bounded positioning tools.
type SyntheticBackgroundSkill struct{}

func (SyntheticBackgroundSkill) Name() string    { return "background-evidence" }
func (SyntheticBackgroundSkill) Version() string { return "1" }
func (SyntheticBackgroundSkill) Run(_ context.Context, _ ProfileInput, evidence []PositioningEvidence) (PositioningSkillResult, error) {
	result := PositioningSkillResult{
		Status:   "insufficient_basis",
		Summary:  "已生成大体区间参考，请结合个人情况、项目最新要求和教师建议综合判断。",
		Evidence: []PositioningEvidence{},
	}
	for _, item := range evidence {
		if item.KnowledgeID == "" || item.KnowledgeVersion == "" || item.SourceType == "" {
			continue
		}
		result.Status = "supported"
		result.Evidence = append(result.Evidence, item)
	}
	return result, nil
}
