package handler

import (
	"context"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeN3 struct {
	sessions     map[string]string
	profile      []byte
	reports      map[string][]byte
	reportOwners map[string]string
	plans        map[string][]byte
	planKeys     map[string]map[string]fakePlanReplay
	planLocked   map[string]time.Time
	searchEvents []fakeSearchEvent
}

type fakeSearchEvent struct {
	owner, key string
	count      int
}

type fakePlanReplay struct {
	id, hash string
	version  int
}

func (f *fakeN3) SaveVolunteerPlan(_ context.Context, owner, key, hash, id string, body []byte) (string, int, error) {
	if f.planLocked == nil {
		f.planLocked = map[string]time.Time{}
	}
	if f.planKeys == nil {
		f.planKeys = map[string]map[string]fakePlanReplay{}
	}
	if f.planKeys[owner] == nil {
		f.planKeys[owner] = map[string]fakePlanReplay{}
	}
	if prior, ok := f.planKeys[owner][key]; ok {
		if prior.hash != hash {
			return "", 0, repository.ErrIdempotencyConflict
		}
		return prior.id, prior.version, nil
	}
	if until, ok := f.planLocked[owner]; ok && time.Now().Before(until) {
		return "", 0, repository.VolunteerPlanLockedError{Until: until}
	}
	defer func() { f.planLocked[owner] = time.Now().Add(48 * time.Hour) }()
	if f.plans == nil {
		f.plans = map[string][]byte{}
	}
	f.plans[owner] = append([]byte(nil), body...)
	entry := fakePlanReplay{id: id, hash: hash, version: 1}
	f.planKeys[owner][key] = entry
	return id, entry.version, nil
}

func (f *fakeN3) UpdateVolunteerSystem(_ context.Context, owner, key, hash, id string, apply func([]byte) ([]byte, error)) (string, int, error) {
	if f.planKeys == nil {
		f.planKeys = map[string]map[string]fakePlanReplay{}
	}
	if f.planKeys[owner] == nil {
		f.planKeys[owner] = map[string]fakePlanReplay{}
	}
	if prior, ok := f.planKeys[owner][key]; ok {
		if prior.hash != hash {
			return "", 0, repository.ErrIdempotencyConflict
		}
		return prior.id, prior.version, nil
	}
	body, err := apply(f.plans[owner])
	if err != nil {
		return "", 0, err
	}
	if f.plans == nil {
		f.plans = map[string][]byte{}
	}
	f.plans[owner] = append([]byte(nil), body...)
	entry := fakePlanReplay{id: id, hash: hash, version: 1}
	f.planKeys[owner][key] = entry
	return id, entry.version, nil
}

func (f *fakeN3) OwnVolunteerPlan(_ context.Context, owner string) ([]byte, error) {
	if body, ok := f.plans[owner]; ok {
		return append([]byte(nil), body...), nil
	}
	return nil, repository.ErrNotFound
}

func (f *fakeN3) TeacherVolunteerPlans(_ context.Context, limit int) ([][]byte, error) {
	items := make([][]byte, 0, limit)
	for owner, body := range f.plans {
		item := `{"student_id":"` + owner + `","plan":` + string(body) + `}`
		items = append(items, []byte(item))
		if len(items) == limit {
			break
		}
	}
	return items, nil
}

func (f *fakeN3) CreateSession(_ context.Context, id, t string) error {
	if f.sessions == nil {
		f.sessions = map[string]string{}
	}
	f.sessions[t] = id
	return nil
}
func (f *fakeN3) RevokeSession(_ context.Context, t string) error { delete(f.sessions, t); return nil }
func (f *fakeN3) ResolveSession(_ context.Context, t string) (string, string, error) {
	id, ok := f.sessions[t]
	if !ok {
		return "", "", errors.New("missing")
	}
	if strings.Contains(id, "teacher") {
		return id, "teacher", nil
	}
	return id, "student", nil
}
func (f *fakeN3) SaveProfile(_ context.Context, owner, key, hash, id string, b []byte) (string, int, error) {
	f.profile = b
	return id, 1, nil
}
func (f *fakeN3) OwnProfile(context.Context, string) ([]byte, error) {
	if f.profile == nil {
		return nil, errors.New("missing")
	}
	return f.profile, nil
}
func (f *fakeN3) LatestProfile(context.Context, string) (string, []byte, error) {
	return "profile-1", f.profile, nil
}
func (f *fakeN3) ReportByKey(context.Context, string, string) (string, int, error) {
	return "", 0, repository.ErrNotFound
}
func (f *fakeN3) SaveReport(_ context.Context, owner, profile, key, hash, id string, r, e []byte) (string, int, error) {
	if f.reports == nil {
		f.reports = map[string][]byte{}
		f.reportOwners = map[string]string{}
	}
	f.reports[id] = r
	f.reportOwners[id] = owner
	return id, 1, nil
}
func (f *fakeN3) OwnReport(_ context.Context, owner, id string) ([]byte, error) {
	if b, ok := f.reports[id]; ok && f.reportOwners[id] == owner {
		return b, nil
	}
	return nil, service.ErrN3NotFound
}

func (f *fakeN3) LatestOwnReport(_ context.Context, owner string) ([]byte, error) {
	for id, body := range f.reports {
		if f.reportOwners[id] == owner {
			return body, nil
		}
	}
	return nil, repository.ErrNotFound
}

func TestLatestOwnReportStudentProjectionAndRoleBoundary(t *testing.T) {
	store := &fakeN3{
		sessions:     map[string]string{"student-one": "n3-student-1", "teacher": "n3-teacher-1"},
		profile:      []byte(`{"institution":"示例大学","grade":3,"major":"计算机","summary":"成绩概况","experiences":[],"preferences":[]}`),
		reports:      map[string][]byte{"report-one": []byte(`{"summary":"冲稳保估算。仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考","status":"insufficient_basis","evidence":[{"secret":"teacher-only"}]}`)},
		reportOwners: map[string]string{"report-one": "n3-student-1"},
	}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	for _, tc := range []struct {
		name, token string
		want        int
	}{{"student", "student-one", http.StatusOK}, {"teacher", "teacher", http.StatusForbidden}, {"anonymous", "", http.StatusUnauthorized}} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/location-reports/me", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
			if tc.want == http.StatusOK && (!strings.Contains(w.Body.String(), "仅代表大体区间") || strings.Contains(w.Body.String(), "insufficient_basis") || strings.Contains(w.Body.String(), "teacher-only")) {
				t.Fatalf("student response was not sanitized: %s", w.Body.String())
			}
		})
	}
	store.reports = map[string][]byte{}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/location-reports/me", nil)
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "student-one"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("missing report status=%d want=%d body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

func TestLocationReportOwnerBoundary(t *testing.T) {
	store := &fakeN3{
		sessions:     map[string]string{"student-one": "n3-student-1", "student-two": "n3-student-2", "teacher": "n3-teacher-1"},
		reports:      map[string][]byte{"report-one": []byte(`{"summary":"synthetic"}`)},
		reportOwners: map[string]string{"report-one": "n3-student-1"},
	}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	for _, tc := range []struct {
		token string
		want  int
	}{
		{token: "student-one", want: http.StatusOK},
		{token: "student-two", want: http.StatusNotFound},
		{token: "teacher", want: http.StatusForbidden},
	} {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/location-reports/report-one", nil)
		r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("token=%s status=%d want=%d", tc.token, w.Code, tc.want)
		}
	}
}
func (f *fakeN3) TeacherProfiles(context.Context) ([][]byte, error) {
	return [][]byte{[]byte(`{"id":"profile-1"}`)}, nil
}
func (f *fakeN3) TeacherInteractions(context.Context, string, int) ([][]byte, error) {
	return [][]byte{[]byte(`{"student_id":"student-1","event_type":"profile_saved","record_id":"profile-1","version":1}`)}, nil
}
func (f *fakeN3) RecordInformationSearch(_ context.Context, owner, key, _ string, count int) error {
	if count < 0 || count > 20 {
		return errors.New("invalid result count")
	}
	f.searchEvents = append(f.searchEvents, fakeSearchEvent{owner: owner, key: key, count: count})
	return nil
}
func (f *fakeN3) TeacherReport(_ context.Context, id string) ([]byte, []byte, error) {
	return []byte(`{"summary":"synthetic"}`), []byte(`[]`), nil
}
func (f *fakeN3) DeleteAccount(context.Context, string) error { return nil }

func TestSyntheticSessionRoleBoundary(t *testing.T) {
	store := &fakeN3{}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	login := httptest.NewRequest("POST", "/api/v1/synthetic-sessions", strings.NewReader(`{"identity":"n3-teacher-1"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, login)
	if w.Code != 200 || w.Result().Cookies()[0].HttpOnly == false {
		t.Fatalf("session: %d", w.Code)
	}
	cookie := w.Result().Cookies()[0]
	r := httptest.NewRequest("POST", "/api/v1/student-profiles", strings.NewReader(`{}`))
	r.AddCookie(cookie)
	r.Header.Set("Idempotency-Key", "k1")
	out := httptest.NewRecorder()
	h.ServeHTTP(out, r)
	if out.Code != 403 {
		t.Fatalf("teacher wrote profile: %d", out.Code)
	}
}

func TestTeacherInteractionHistoryRoleBoundary(t *testing.T) {
	store := &fakeN3{sessions: map[string]string{"student": "n3-student-1", "teacher": "n3-teacher-1"}}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	for _, tc := range []struct {
		name  string
		token string
		want  int
	}{{"student", "student", http.StatusForbidden}, {"teacher", "teacher", http.StatusOK}, {"anonymous", "", http.StatusUnauthorized}} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/student-interactions", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
			if tc.want != http.StatusOK && strings.Contains(w.Body.String(), "profile_saved") {
				t.Fatal("interaction data leaked to non-teacher")
			}
		})
	}
}

func TestTeacherCanReadOneStudentInteractionHistory(t *testing.T) {
	store := &fakeN3{sessions: map[string]string{"teacher": "n3-teacher-1"}}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	r := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/student-interactions/student-1", nil)
	r.AddCookie(&http.Cookie{Name: "n3_session", Value: "teacher"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "profile_saved") {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestInformationSearchInteractionRoleAndBounds(t *testing.T) {
	store := &fakeN3{sessions: map[string]string{"student": "n3-student-1", "teacher": "n3-teacher-1"}}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	for _, tc := range []struct {
		name, token, body string
		want              int
	}{{"student", "student", `{"result_count":4}`, http.StatusCreated}, {"teacher", "teacher", `{"result_count":4}`, http.StatusForbidden}, {"anonymous", "", `{"result_count":4}`, http.StatusUnauthorized}, {"too many results", "student", `{"result_count":21}`, http.StatusBadRequest}, {"negative results", "student", `{"result_count":-1}`, http.StatusBadRequest}, {"missing count", "student", `{}`, http.StatusBadRequest}, {"query text rejected", "student", `{"result_count":4,"query":"秘密"}`, http.StatusBadRequest}} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/v1/student-interactions/information-search", strings.NewReader(tc.body))
			r.Header.Set("Idempotency-Key", "search-key-1")
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
		})
	}
	if len(store.searchEvents) != 1 || store.searchEvents[0].owner != "n3-student-1" || store.searchEvents[0].count != 4 {
		t.Fatalf("unexpected stored search metadata: %+v", store.searchEvents)
	}
}

func TestSyntheticAuthDisabledKeepsDefaultHandler(t *testing.T) {
	h := WithN3(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }), false, service.N3{Store: repository.N3Store(&fakeN3{})})
	r := httptest.NewRequest("GET", "/api/v1/student-profiles/me", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatalf("disabled route status=%d", w.Code)
	}
}

func TestSyntheticSessionInputBoundaries(t *testing.T) {
	store := &fakeN3{}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	cases := []struct {
		name   string
		target string
		method string
		body   string
		want   int
	}{
		{name: "wrong method", target: "/api/v1/synthetic-sessions", method: http.MethodGet, want: http.StatusMethodNotAllowed},
		{name: "query rejected", target: "/api/v1/synthetic-sessions?identity=n3-teacher-1", method: http.MethodPost, body: `{"identity":"n3-teacher-1"}`, want: http.StatusBadRequest},
		{name: "oversized body rejected", target: "/api/v1/synthetic-sessions", method: http.MethodPost, body: `{"identity":"n3-student-1","padding":"` + strings.Repeat("x", 5000) + `"}`, want: http.StatusBadRequest},
		{name: "unknown field rejected", target: "/api/v1/synthetic-sessions", method: http.MethodPost, body: `{"identity":"n3-student-1","role":"teacher"}`, want: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
			if len(store.sessions) != 0 {
				t.Fatal("rejected request created a session")
			}
		})
	}
}

func TestVolunteerPlanOwnerAndIdempotency(t *testing.T) {
	store := &fakeN3{sessions: map[string]string{"student-one": "n3-student-1", "student-two": "n3-student-2", "teacher": "n3-teacher-1"}}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	request := func(method, token, key, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/v1/student-volunteer-plans/me", strings.NewReader(body))
		if token != "" {
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: token})
		}
		if key != "" {
			r.Header.Set("Idempotency-Key", key)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	plan := `{"title":"计算机方向方案","choices":[{"institution":"示例大学","college":"计算学院","program":"计算机"}]}`
	first := request(http.MethodPut, "student-one", "plan-v1", plan)
	if first.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", first.Code, first.Body.String())
	}
	replay := request(http.MethodPut, "student-one", "plan-v1", plan)
	if replay.Code != http.StatusCreated {
		t.Fatalf("same-key replay status=%d body=%s", replay.Code, replay.Body.String())
	}
	var firstBody, replayBody struct {
		Data struct {
			ID      string `json:"id"`
			Version int    `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &firstBody); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(replay.Body.Bytes(), &replayBody); err != nil {
		t.Fatal(err)
	}
	if firstBody.Data.ID == "" || replayBody.Data.ID != firstBody.Data.ID || replayBody.Data.Version != firstBody.Data.Version {
		t.Fatalf("same-key replay changed result: first=%+v replay=%+v", firstBody.Data, replayBody.Data)
	}
	conflict := request(http.MethodPut, "student-one", "plan-v1", `{"title":"其他方案","choices":[{"institution":"示例大学","program":"计算机"}]}`)
	if conflict.Code != http.StatusConflict {
		t.Fatalf("changed payload replay status=%d", conflict.Code)
	}
	if got := request(http.MethodGet, "student-one", "", ""); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), "计算机方向方案") {
		t.Fatalf("owner could not read own plan: %d %s", got.Code, got.Body.String())
	}
	if got := request(http.MethodGet, "student-two", "", ""); got.Code != http.StatusNotFound || strings.Contains(got.Body.String(), "计算机方向方案") {
		t.Fatalf("foreign plan leaked: %d %s", got.Code, got.Body.String())
	}
	if got := request(http.MethodPut, "teacher", "teacher-key", plan); got.Code != http.StatusForbidden {
		t.Fatalf("teacher wrote a student plan: %d", got.Code)
	}
	if got := request(http.MethodGet, "", "", ""); got.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous plan read status=%d", got.Code)
	}
}

func TestTeacherVolunteerPlanListRoleBoundary(t *testing.T) {
	store := &fakeN3{
		sessions: map[string]string{"student": "n3-student-1", "teacher": "n3-teacher-1"},
		plans:    map[string][]byte{"n3-student-1": []byte(`{"title":"方案A","choices":[]}`)},
	}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	for _, tc := range []struct {
		name, token string
		want        int
	}{
		{name: "teacher", token: "teacher", want: http.StatusOK},
		{name: "student", token: "student", want: http.StatusForbidden},
		{name: "anonymous", want: http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/student-volunteer-plans", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: "n3_session", Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tc.want, w.Body.String())
			}
			if tc.want == http.StatusOK && !strings.Contains(w.Body.String(), "方案A") {
				t.Fatal("teacher list omitted the student plan")
			}
		})
	}
}

func TestVolunteerPlanEnforcesOfficialLimits(t *testing.T) {
	store := &fakeN3{sessions: map[string]string{"student-one": "n3-student-1"}}
	h := WithN3(http.NotFoundHandler(), true, service.N3{Store: store})
	request := func(key, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPut, "/api/v1/student-volunteer-plans/me", strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "n3_session", Value: "student-one"})
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	choice := func(i int) string {
		return `{"institution":"示例大学` + string(rune('0'+i)) + `","college":"计算学院","program":"计算机"}`
	}
	four := `{"title":"四个平行志愿","choices":[` + choice(1) + `,` + choice(2) + `,` + choice(3) + `,` + choice(4) + `]}`
	if got := request("plan-four", four); got.Code != http.StatusConflict {
		t.Fatalf("fourth parallel choice accepted: status=%d body=%s", got.Code, got.Body.String())
	}
	first := request("plan-first", `{"title":"第一志愿","choices":[`+choice(1)+`]}`)
	if first.Code != http.StatusCreated {
		t.Fatalf("first submission status=%d body=%s", first.Code, first.Body.String())
	}
	second := request("plan-second", `{"title":"锁定后再改","choices":[`+choice(2)+`]}`)
	if second.Code != http.StatusConflict {
		t.Fatalf("plan changed inside 48h lock: status=%d body=%s", second.Code, second.Body.String())
	}
	if !strings.Contains(second.Body.String(), "lock_until") {
		t.Fatalf("lock response lacks lock_until: %s", second.Body.String())
	}
}

var fakeOverviewDocument = []byte(`{"schema_version":2,"title":"我的推免志愿","qualification":{"eligible":true,"confirmed":true},"acknowledged":true,"personal_info":{"basic":{"name":"演示学生","institution":"北京交通大学","major":"计算机科学与技术"},"study_work":{"school":"北京交通大学"},"enrollment":{"student_id":"20260001"},"contact":{"phone":"13800000000","email":"student@example.edu.cn"},"household":{"province":"北京市"}},"fee":{"amount":100,"paid":true,"paid_at":"2026-12-05T02:26:59Z"},"choices":[{"id":"c1","institution":"北京大学","college":"计算机学院","program":"计算机技术","status":"admission_accepted","submitted_at":"2026-12-05T02:14:00Z"}],"interview_notices":[{"id":"i1","choice_id":"c1","institution":"北京大学","status":"accepted"}],"admission_notices":[{"id":"a1","choice_id":"c1","institution":"北京大学","status":"pending"}],"messages":[{"id":"m1","text":"演练：北京大学 发来待录取通知","created_at":"2026-12-05T02:28:34Z"}]}`)

func (f *fakeN3) TeacherVolunteerSnapshots(context.Context, int) ([]repository.TeacherVolunteerSnapshot, error) {
	return []repository.TeacherVolunteerSnapshot{{
		StudentID: "n3-student-1", Username: "demo01", Version: 4,
		UpdatedAt: time.Date(2026, 9, 24, 6, 0, 0, 0, time.UTC), Document: fakeOverviewDocument,
	}}, nil
}

func (f *fakeN3) TeacherVolunteerSnapshot(_ context.Context, studentID string) (repository.TeacherVolunteerSnapshot, error) {
	if studentID != "n3-student-1" {
		return repository.TeacherVolunteerSnapshot{}, repository.ErrNotFound
	}
	return repository.TeacherVolunteerSnapshot{StudentID: studentID, Username: "demo01", Version: 4, UpdatedAt: time.Date(2026, 9, 24, 6, 0, 0, 0, time.UTC), Document: fakeOverviewDocument}, nil
}
