package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"group-platform/internal/repository"
)

type N3 struct {
	Store   repository.N3Store
	Catalog repository.PositioningCatalogSearch
}

var ErrN3NotFound = repository.ErrNotFound
var ErrIdempotencyConflict = repository.ErrIdempotencyConflict

type ProfileInput struct {
	Institution string   `json:"institution"`
	Grade       int      `json:"grade"`
	Major       string   `json:"major"`
	Summary     string   `json:"summary"`
	Experiences []string `json:"experiences"`
	Preferences []string `json:"preferences"`
}

type VolunteerChoice struct {
	Institution string `json:"institution"`
	College     string `json:"college"`
	Program     string `json:"program"`
}

type VolunteerPlanInput struct {
	Title   string            `json:"title"`
	Choices []VolunteerChoice `json:"choices"`
}

func (p VolunteerPlanInput) Validate() bool {
	if utf8Length(strings.TrimSpace(p.Title)) < 1 || utf8Length(p.Title) > 80 || len(p.Choices) < 1 || len(p.Choices) > 8 {
		return false
	}
	seen := map[string]struct{}{}
	for _, choice := range p.Choices {
		institution := strings.TrimSpace(choice.Institution)
		college := strings.TrimSpace(choice.College)
		program := strings.TrimSpace(choice.Program)
		if utf8Length(institution) < 1 || utf8Length(institution) > 80 || utf8Length(college) > 80 || utf8Length(program) < 1 || utf8Length(program) > 120 {
			return false
		}
		key := strings.Join([]string{institution, college, program}, "\x00")
		if _, exists := seen[key]; exists {
			return false
		}
		seen[key] = struct{}{}
	}
	return true
}

type volunteerPlanStore interface {
	SaveVolunteerPlan(context.Context, string, string, string, string, []byte) (string, int, error)
	OwnVolunteerPlan(context.Context, string) ([]byte, error)
	TeacherVolunteerPlans(context.Context, int) ([][]byte, error)
}
type n3KnowledgeFixture struct {
	ID, Version, Status       string
	Majors                    []string
	Summary, Excerpt, Locator string
}

var approvedN3Knowledge = []n3KnowledgeFixture{{ID: "fixture-computing-v1", Version: "1", Status: "approved", Majors: []string{"计算机", "人工智能"}, Summary: "合成知识提示可继续了解计算与智能方向的课程准备，并补充项目实践。", Excerpt: "虚构审核条目：示例方向关注基础课程与项目实践。", Locator: "方向准备/课程与项目"}}

func (p ProfileInput) Validate() bool {
	if p.Grade < 1 || p.Grade > 8 || len(p.Experiences) > 8 || len(p.Preferences) > 8 {
		return false
	}
	if utf8Length(strings.TrimSpace(p.Institution)) < 1 || utf8Length(p.Institution) > 120 {
		return false
	}
	if utf8Length(strings.TrimSpace(p.Major)) < 1 || utf8Length(p.Major) > 120 {
		return false
	}
	if utf8Length(strings.TrimSpace(p.Summary)) < 1 || utf8Length(p.Summary) > 300 {
		return false
	}
	for _, x := range p.Experiences {
		if utf8Length(strings.TrimSpace(x)) < 1 || utf8Length(x) > 300 {
			return false
		}
	}
	for _, x := range p.Preferences {
		if utf8Length(strings.TrimSpace(x)) < 1 || utf8Length(x) > 120 {
			return false
		}
	}
	return true
}
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func (n N3) Session(ctx context.Context, id, token string) error {
	return n.Store.CreateSession(ctx, id, token)
}
func (n N3) Revoke(ctx context.Context, token string) error { return n.Store.RevokeSession(ctx, token) }
func (n N3) Actor(ctx context.Context, token string) (string, string, error) {
	return n.Store.ResolveSession(ctx, token)
}
func (n N3) OwnProfile(ctx context.Context, id string) ([]byte, error) {
	return n.Store.OwnProfile(ctx, id)
}
func (n N3) OwnReport(ctx context.Context, owner, id string) ([]byte, error) {
	body, err := n.Store.OwnReport(ctx, owner, id)
	if err != nil {
		return nil, err
	}
	return studentReportSummary(body)
}
func (n N3) LatestOwnReport(ctx context.Context, owner string) ([]byte, error) {
	store, ok := n.Store.(repository.StudentPositioningReadStore)
	if !ok {
		return nil, errors.New("student positioning read store unavailable")
	}
	body, err := store.LatestOwnReport(ctx, owner)
	if err != nil {
		return nil, err
	}
	return studentReportSummary(body)
}
func studentReportSummary(body []byte) ([]byte, error) {
	var internal struct {
		Summary string `json:"summary"`
	}
	if json.Unmarshal(body, &internal) != nil {
		return nil, errors.New("invalid stored report")
	}
	return json.Marshal(map[string]string{"summary": internal.Summary})
}
func (n N3) TeacherProfiles(ctx context.Context) ([][]byte, error) {
	return n.Store.TeacherProfiles(ctx)
}
func (n N3) TeacherReport(ctx context.Context, id string) ([]byte, []byte, error) {
	return n.Store.TeacherReport(ctx, id)
}
func (n N3) Delete(ctx context.Context, id string) error { return n.Store.DeleteAccount(ctx, id) }

func (n N3) SaveVolunteerPlan(ctx context.Context, owner, key string, plan VolunteerPlanInput) (string, int, error) {
	if !plan.Validate() {
		return "", 0, errors.New("invalid volunteer plan")
	}
	store, ok := n.Store.(volunteerPlanStore)
	if !ok {
		return "", 0, errors.New("volunteer plan store unavailable")
	}
	body, err := json.Marshal(plan)
	if err != nil {
		return "", 0, err
	}
	id, err := randomID()
	if err != nil {
		return "", 0, err
	}
	return store.SaveVolunteerPlan(ctx, owner, key, digest(body), id, body)
}

func (n N3) OwnVolunteerPlan(ctx context.Context, owner string) ([]byte, error) {
	store, ok := n.Store.(volunteerPlanStore)
	if !ok {
		return nil, errors.New("volunteer plan store unavailable")
	}
	return store.OwnVolunteerPlan(ctx, owner)
}

func (n N3) TeacherVolunteerPlans(ctx context.Context) ([][]byte, error) {
	store, ok := n.Store.(volunteerPlanStore)
	if !ok {
		return nil, errors.New("volunteer plan store unavailable")
	}
	return store.TeacherVolunteerPlans(ctx, 20)
}

func (n N3) TeacherInteractions(ctx context.Context, studentID string) ([][]byte, error) {
	store, ok := n.Store.(repository.StudentInteractionStore)
	if !ok {
		return nil, errors.New("student interaction store unavailable")
	}
	return store.TeacherInteractions(ctx, studentID, 100)
}
func (n N3) RecordInformationSearch(ctx context.Context, owner, key string, resultCount int) error {
	if resultCount < 0 || resultCount > 20 {
		return errors.New("invalid result count")
	}
	store, ok := n.Store.(repository.StudentInteractionStore)
	if !ok {
		return errors.New("student interaction store unavailable")
	}
	body, err := json.Marshal(struct {
		ResultCount int `json:"result_count"`
	}{ResultCount: resultCount})
	if err != nil {
		return err
	}
	return store.RecordInformationSearch(ctx, owner, key, digest(body), resultCount)
}
func (n N3) Profile(ctx context.Context, owner, key string, p ProfileInput) (string, int, error) {
	b, _ := json.Marshal(p)
	if !p.Validate() {
		return "", 0, errors.New("invalid")
	}
	id, err := randomID()
	if err != nil {
		return "", 0, err
	}
	return n.Store.SaveProfile(ctx, owner, key, digest(b), id, b)
}
func (n N3) Generate(ctx context.Context, owner, role, key string) (string, int, error) {
	if owner == "" || role != "student" {
		return "", 0, ErrPositioningForbidden
	}
	prior, version, err := n.Store.ReportByKey(ctx, owner, key)
	if err == nil {
		return prior, version, nil
	}
	if !errors.Is(err, ErrN3NotFound) {
		return "", 0, err
	}
	positioned, err := (PositioningAgent{Skills: []PositioningSkill{SyntheticBackgroundSkill{}}}).RunMCP(ctx, owner, role, n.Store, n.Catalog)
	if err != nil {
		return "", 0, err
	}
	positioned.Summary += "\n仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考"
	profileID := positioned.ProfileID
	report := map[string]any{"status": positioned.Status, "summary": positioned.Summary, "profile_id": profileID, "template_version": "n3-template-v1", "skill_versions": positioned.SkillVersions}
	rb, _ := json.Marshal(report)
	eb, _ := json.Marshal(positioned.Evidence)
	id, err := randomID()
	if err != nil {
		return "", 0, err
	}
	return n.Store.SaveReport(ctx, owner, profileID, key, digest(append(positioned.ProfilePayload, []byte(key)...)), id, rb, eb)
}
func randomID() (string, error) {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return hex.EncodeToString(b), nil
}
