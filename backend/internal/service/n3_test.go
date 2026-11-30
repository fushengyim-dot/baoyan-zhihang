package service

import (
	"context"
	"encoding/json"
	"group-platform/internal/repository"
	"strings"
	"testing"
)

func TestNormalProfileValidation(t *testing.T) {
	p := ProfileInput{Institution: "示例本科院校甲", Grade: 3, Major: "计算机", Summary: "合成成绩区间A", Experiences: []string{"合成课程项目"}, Preferences: []string{"计算与智能方向"}}
	if !p.Validate() {
		t.Fatal("valid bounded profile rejected")
	}
}

type interactionTestStore struct {
	repository.N3Store
	owner, key, hash string
	count            int
	events           [][]byte
	plans            [][]byte
}

func (s *interactionTestStore) RecordInformationSearch(_ context.Context, owner, key, hash string, count int) error {
	s.owner, s.key, s.hash, s.count = owner, key, hash, count
	return nil
}

func (s *interactionTestStore) TeacherInteractions(_ context.Context, _ string, _ int) ([][]byte, error) {
	return s.events, nil
}
func (s *interactionTestStore) SaveVolunteerPlan(_ context.Context, _, _, _, id string, _ []byte) (string, int, error) {
	return id, 1, nil
}
func (s *interactionTestStore) OwnVolunteerPlan(context.Context, string) ([]byte, error) {
	return []byte(`{"title":"saved"}`), nil
}
func (s *interactionTestStore) TeacherVolunteerPlans(context.Context, int) ([][]byte, error) {
	return s.plans, nil
}

func TestInformationSearchMetadataBoundsAndHash(t *testing.T) {
	store := &interactionTestStore{}
	service := N3{Store: store}
	if err := service.RecordInformationSearch(context.Background(), "student-1", "key-1", 20); err != nil {
		t.Fatal(err)
	}
	if store.owner != "student-1" || store.key != "key-1" || store.count != 20 || store.hash == "" {
		t.Fatalf("metadata was not passed to repository: %+v", store)
	}
	for _, count := range []int{-1, 21} {
		if err := service.RecordInformationSearch(context.Background(), "student-1", "key-2", count); err == nil {
			t.Fatalf("invalid result count %d was accepted", count)
		}
	}
}

func TestAccountSessionStorePreservesOptionalStudentCapabilities(t *testing.T) {
	base := &interactionTestStore{events: [][]byte{[]byte(`{"event_type":"information_search_completed"}`)}, plans: [][]byte{[]byte(`{"title":"plan"}`)}}
	store := AccountSessionStore{N3Store: base}
	service := N3{Store: store}
	if err := service.RecordInformationSearch(context.Background(), "student-1", "key-1", 2); err != nil {
		t.Fatalf("search event: %v", err)
	}
	events, err := service.TeacherInteractions(context.Background(), "student-1")
	if err != nil || len(events) != 1 {
		t.Fatalf("events=%v err=%v", events, err)
	}
	_, _, err = service.SaveVolunteerPlan(context.Background(), "student-1", "plan-key", VolunteerPlanInput{Title: "plan", Choices: []VolunteerChoice{{Institution: "示例大学", Program: "计算机"}}})
	if err != nil {
		t.Fatalf("save plan: %v", err)
	}
	if _, err := service.OwnVolunteerPlan(context.Background(), "student-1"); err != nil {
		t.Fatalf("read own plan: %v", err)
	}
	plans, err := service.TeacherVolunteerPlans(context.Background())
	if err != nil || len(plans) != 1 {
		t.Fatalf("plans=%v err=%v", plans, err)
	}
}
func TestFailureProfileBounds(t *testing.T) {
	p := ProfileInput{Institution: "示例本科院校甲", Grade: 3, Major: "计算机", Summary: "合成成绩区间A", Experiences: make([]string, 9)}
	if p.Validate() {
		t.Fatal("oversized experience list accepted")
	}
	p = ProfileInput{Institution: "示例本科院校甲", Grade: 9, Major: "计算机", Summary: "合成成绩区间A"}
	if p.Validate() {
		t.Fatal("invalid grade accepted")
	}
}

func TestFailureProfileFieldBounds(t *testing.T) {
	valid := ProfileInput{Institution: "示例本科院校甲", Grade: 3, Major: "计算机", Summary: "合成成绩区间A", Experiences: []string{"合成课程项目"}, Preferences: []string{"计算与智能方向"}}
	tests := []struct {
		name   string
		mutate func(*ProfileInput)
	}{
		{"blank institution", func(p *ProfileInput) { p.Institution = "  " }},
		{"overlong institution", func(p *ProfileInput) { p.Institution = strings.Repeat("校", 121) }},
		{"blank major", func(p *ProfileInput) { p.Major = "" }},
		{"overlong summary", func(p *ProfileInput) { p.Summary = strings.Repeat("分", 301) }},
		{"blank experience item", func(p *ProfileInput) { p.Experiences = []string{" "} }},
		{"overlong preference", func(p *ProfileInput) { p.Preferences = []string{strings.Repeat("方", 121)} }},
		{"too many preferences", func(p *ProfileInput) { p.Preferences = make([]string, 9) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := valid
			tt.mutate(&p)
			if p.Validate() {
				t.Fatal("invalid profile value accepted")
			}
		})
	}
	valid.Experiences = make([]string, 8)
	for i := range valid.Experiences {
		valid.Experiences[i] = "合成课程项目"
	}
	valid.Preferences = make([]string, 8)
	for i := range valid.Preferences {
		valid.Preferences[i] = "计算与智能方向"
	}
	if !valid.Validate() {
		t.Fatal("maximum allowed list sizes rejected")
	}
}

func TestVolunteerPlanValidation(t *testing.T) {
	valid := VolunteerPlanInput{Title: "计算机方向", Choices: []VolunteerChoice{{Institution: "示例大学", College: "计算学院", Program: "计算机"}, {Institution: "另一所大学", Program: "人工智能"}}}
	if !valid.Validate() {
		t.Fatal("valid ordered plan rejected")
	}
	tests := []struct {
		name string
		plan VolunteerPlanInput
	}{
		{name: "empty title", plan: VolunteerPlanInput{Choices: valid.Choices}},
		{name: "no choices", plan: VolunteerPlanInput{Title: "空方案"}},
		{name: "duplicate choice", plan: VolunteerPlanInput{Title: "重复", Choices: []VolunteerChoice{valid.Choices[0], valid.Choices[0]}}},
		{name: "missing institution", plan: VolunteerPlanInput{Title: "缺学校", Choices: []VolunteerChoice{{Program: "计算机"}}}},
		{name: "missing program", plan: VolunteerPlanInput{Title: "缺专业", Choices: []VolunteerChoice{{Institution: "示例大学"}}}},
		{name: "overlong field", plan: VolunteerPlanInput{Title: "过长", Choices: []VolunteerChoice{{Institution: strings.Repeat("院", 81), Program: "计算机"}}}},
		{name: "too many choices", plan: VolunteerPlanInput{Title: "过多", Choices: make([]VolunteerChoice, 9)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.plan.Validate() {
				t.Fatal("invalid plan accepted")
			}
		})
	}
}

type n3ReportStore struct {
	profile                               []byte
	report                                []byte
	evidence                              []byte
	owner, profileID, key, hash, reportID string
}

func (s *n3ReportStore) CreateSession(context.Context, string, string) error { return nil }
func (s *n3ReportStore) RevokeSession(context.Context, string) error         { return nil }
func (s *n3ReportStore) ResolveSession(context.Context, string) (string, string, error) {
	return "", "", nil
}
func (s *n3ReportStore) SaveProfile(context.Context, string, string, string, string, []byte) (string, int, error) {
	return "", 0, nil
}
func (s *n3ReportStore) OwnProfile(context.Context, string) ([]byte, error) { return nil, nil }
func (s *n3ReportStore) LatestProfile(context.Context, string) (string, []byte, error) {
	return "profile-v2", s.profile, nil
}
func (s *n3ReportStore) ReportByKey(context.Context, string, string) (string, int, error) {
	return "", 0, repository.ErrNotFound
}
func (s *n3ReportStore) SaveReport(_ context.Context, owner, profileID, key, hash, reportID string, report, evidence []byte) (string, int, error) {
	s.owner, s.profileID, s.key, s.hash, s.reportID = owner, profileID, key, hash, reportID
	s.report, s.evidence = append([]byte(nil), report...), append([]byte(nil), evidence...)
	return reportID, 1, nil
}
func (s *n3ReportStore) OwnReport(context.Context, string, string) ([]byte, error) {
	return append([]byte(nil), s.report...), nil
}
func (s *n3ReportStore) LatestOwnReport(context.Context, string) ([]byte, error) {
	if len(s.report) == 0 {
		return nil, repository.ErrNotFound
	}
	return append([]byte(nil), s.report...), nil
}
func (s *n3ReportStore) TeacherProfiles(context.Context) ([][]byte, error) { return nil, nil }
func (s *n3ReportStore) TeacherReport(context.Context, string) ([]byte, []byte, error) {
	return nil, nil, nil
}
func (s *n3ReportStore) DeleteAccount(context.Context, string) error { return nil }

func (s *n3ReportStore) SearchPublishedCatalog(context.Context, string, string, int) ([]repository.CatalogRecord, error) {
	return nil, nil
}

func TestNormalGenerateReportEvidenceAndInsufficientBasis(t *testing.T) {
	for _, tc := range []struct {
		name, major, wantStatus string
		wantEvidence            int
	}{
		{name: "approved synthetic evidence", major: "计算机", wantStatus: "supported", wantEvidence: 1},
		{name: "no matching approved evidence", major: "材料科学", wantStatus: "insufficient_basis", wantEvidence: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profile, _ := json.Marshal(ProfileInput{Institution: "示例本科院校甲", Grade: 3, Major: tc.major, Summary: "合成成绩区间A"})
			store := &n3ReportStore{profile: profile}
			id, version, err := (N3{Store: store, Catalog: store}).Generate(context.Background(), "synthetic-student", "student", "request-1")
			if err != nil || id == "" || version != 1 {
				t.Fatalf("id=%q version=%d err=%v", id, version, err)
			}
			if store.owner != "synthetic-student" || store.profileID != "profile-v2" || store.key != "request-1" || store.hash == "" {
				t.Fatal("report persistence contract was not preserved")
			}
			var report struct {
				Status    string `json:"status"`
				Summary   string `json:"summary"`
				ProfileID string `json:"profile_id"`
				Template  string `json:"template_version"`
			}
			if err := json.Unmarshal(store.report, &report); err != nil {
				t.Fatal(err)
			}
			var evidence []map[string]any
			if err := json.Unmarshal(store.evidence, &evidence); err != nil {
				t.Fatal(err)
			}
			if report.Status != tc.wantStatus || report.ProfileID != "profile-v2" || report.Template == "" || !strings.Contains(report.Summary, "仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考") || len(evidence) != tc.wantEvidence {
				t.Fatalf("report=%+v evidence=%v", report, evidence)
			}
			visible, err := (N3{Store: store}).OwnReport(context.Background(), "synthetic-student", id)
			if err != nil || strings.Contains(string(visible), tc.wantStatus) || strings.Contains(string(visible), "依据不足") || strings.Contains(string(visible), "profile_id") || strings.Contains(string(visible), "evidence") {
				t.Fatalf("student report exposed internal diagnostics: body=%s err=%v", visible, err)
			}
			if tc.wantEvidence == 1 && (evidence[0]["knowledge_id"] == "" || evidence[0]["knowledge_version"] == "" || evidence[0]["locator"] == "") {
				t.Fatal("supported report omitted its evidence reference")
			}
			latest, err := (N3{Store: store}).LatestOwnReport(context.Background(), "synthetic-student")
			if err != nil || strings.Contains(string(latest), tc.wantStatus) || strings.Contains(string(latest), "evidence") || !strings.Contains(string(latest), "仅代表大体区间") {
				t.Fatalf("latest student report was not safely projected: body=%s err=%v", latest, err)
			}
		})
	}
}

func TestReportGivesThreeTiersWithoutAbsoluteClaims(t *testing.T) {
	profile, _ := json.Marshal(ProfileInput{
		Institution: "示例本科院校甲", Grade: 3, Major: "计算机", Summary: "专业前 15%",
		Experiences: []string{"课程项目"}, Preferences: []string{"计算与智能方向"},
	})
	store := &n3ReportStore{profile: profile}
	if _, _, err := (N3{Store: store, Catalog: store}).Generate(context.Background(), "synthetic-student", "student", "request-tiers"); err != nil {
		t.Fatal(err)
	}
	var report struct {
		Summary string `json:"summary"`
	}
	if err := json.Unmarshal(store.report, &report); err != nil {
		t.Fatal(err)
	}
	for _, tier := range []string{"冲刺", "匹配", "保底"} {
		if !strings.Contains(report.Summary, tier) {
			t.Fatalf("report missing tier %s: %s", tier, report.Summary)
		}
	}
	if !strings.Contains(report.Summary, "依据") {
		t.Fatalf("tiers lack evidence basis: %s", report.Summary)
	}
	forbidden := []string{"稳上", "必录", "100%"}
	for _, word := range forbidden {
		if strings.Contains(report.Summary, word) {
			t.Fatalf("report contains absolute claim %q: %s", word, report.Summary)
		}
	}
}
