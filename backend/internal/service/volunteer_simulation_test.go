package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"group-platform/internal/repository"
)

type volunteerSimulationTestStore struct {
	repository.N3Store
	body    []byte
	version int
}

func (s *volunteerSimulationTestStore) OwnVolunteerPlan(context.Context, string) ([]byte, error) {
	if len(s.body) == 0 {
		return nil, repository.ErrNotFound
	}
	return append([]byte(nil), s.body...), nil
}

func (s *volunteerSimulationTestStore) UpdateVolunteerSystem(_ context.Context, _, _, _, id string, apply func([]byte) ([]byte, error)) (string, int, error) {
	body, err := apply(append([]byte(nil), s.body...))
	if err != nil {
		return "", 0, err
	}
	s.body = append([]byte(nil), body...)
	s.version++
	return id, s.version, nil
}

func completePersonalInfo() PersonalInfo {
	return PersonalInfo{
		Basic:      PersonalBasic{Name: "演示学生", Gender: "女", Institution: "北京交通大学", Major: "计算机科学与技术", Grade: "4"},
		Household:  HouseholdInfo{Province: "北京市", City: "北京市"},
		StudyWork:  StudyWorkInfo{School: "北京交通大学", Major: "计算机科学与技术", Rank: "前 10%"},
		Enrollment: EnrollmentInfo{StudentID: "20260001", Level: "本科", EnrollmentYear: 2023},
		Contact:    ContactInfo{Phone: "13800000000", Email: "student@example.edu.cn"},
		Military:   MilitaryInfo{Status: "未入伍"},
	}
}

func simulationChoice(institution string) SimulationChoice {
	return SimulationChoice{
		Province: "北京市", Institution: institution, Level: "硕士", College: "计算机学院",
		Program: "计算机技术", StudyMode: "全日制", ResearchDirection: "不区分研究方向", Advisor: "不区分导师",
	}
}

func simulationService(store *volunteerSimulationTestStore, now time.Time) N3 {
	return N3{Store: store, Now: func() time.Time { return now }}
}

func prepareVolunteerSimulation(t *testing.T, service N3) {
	t.Helper()
	for _, action := range []VolunteerSimulationAction{
		{Action: "confirm_qualification"},
		{Action: "acknowledge"},
		{Action: "save_personal_info", PersonalInfo: completePersonalInfo()},
		{Action: "pay_fee"},
	} {
		if _, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", action.Action+"-key", action); err != nil {
			t.Fatalf("prepare %s: %v", action.Action, err)
		}
	}
}

func submitSimulationChoice(t *testing.T, service N3, institution string) SimulationChoice {
	t.Helper()
	doc, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "submit-"+institution, VolunteerSimulationAction{Action: "submit_choice", Choice: simulationChoice(institution)})
	if err != nil {
		t.Fatalf("submit %s: %v", institution, err)
	}
	return doc.Choices[len(doc.Choices)-1]
}

func TestVolunteerSimulationRequiresPrerequisitesAndThreeChoices(t *testing.T) {
	now := time.Date(2026, 9, 21, 9, 0, 0, 0, time.UTC)
	store := &volunteerSimulationTestStore{}
	service := simulationService(store, now)
	_, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "too-early", VolunteerSimulationAction{Action: "submit_choice", Choice: simulationChoice("北京大学")})
	var conflict VolunteerSimulationConflictError
	if !errors.As(err, &conflict) || conflict.Code != "prerequisites_incomplete" {
		t.Fatalf("missing prerequisites accepted: %v", err)
	}
	prepareVolunteerSimulation(t, service)
	first := submitSimulationChoice(t, service, "北京大学")
	now = now.Add(2 * time.Hour)
	service = simulationService(store, now)
	second := submitSimulationChoice(t, service, "上海交通大学")
	submitSimulationChoice(t, service, "北京交通大学")
	if first.ID == second.ID || first.UnlockAt == second.UnlockAt {
		t.Fatalf("choices share id or unlock time: %+v %+v", first, second)
	}
	submittedAt, submitErr := time.Parse(time.RFC3339, first.SubmittedAt)
	unlockAt, unlockErr := time.Parse(time.RFC3339, first.UnlockAt)
	if submitErr != nil || unlockErr != nil || unlockAt.Sub(submittedAt) != 48*time.Hour {
		t.Fatalf("submitted=%q unlock=%q submitErr=%v unlockErr=%v", first.SubmittedAt, first.UnlockAt, submitErr, unlockErr)
	}
	_, err = service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "fourth", VolunteerSimulationAction{Action: "submit_choice", Choice: simulationChoice("浙江大学")})
	if !errors.As(err, &conflict) || conflict.Code != "choice_limit" {
		t.Fatalf("fourth active choice accepted: %v", err)
	}
}

func TestVolunteerSimulationPerChoiceLockAndRejectionReleasesSlot(t *testing.T) {
	now := time.Date(2026, 9, 21, 9, 0, 0, 0, time.UTC)
	store := &volunteerSimulationTestStore{}
	service := simulationService(store, now)
	prepareVolunteerSimulation(t, service)
	first := submitSimulationChoice(t, service, "北京大学")
	now = now.Add(2 * time.Hour)
	service = simulationService(store, now)
	second := submitSimulationChoice(t, service, "上海交通大学")
	_, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "withdraw-a", VolunteerSimulationAction{Action: "withdraw_choice", ChoiceID: first.ID})
	var conflict VolunteerSimulationConflictError
	if !errors.As(err, &conflict) || conflict.Code != "choice_locked" || conflict.UnlockAt != first.UnlockAt {
		t.Fatalf("withdraw did not return first choice unlock time: %+v", err)
	}
	doc, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "reject-b", VolunteerSimulationAction{Action: "institution_rejection", ChoiceID: second.ID})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Choices[1].Status != "institution_rejected" {
		t.Fatalf("choice status=%q", doc.Choices[1].Status)
	}
	if _, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "replacement", VolunteerSimulationAction{Action: "submit_choice", Choice: simulationChoice("浙江大学")}); err != nil {
		t.Fatalf("rejected choice still occupies slot: %v", err)
	}
}

func TestVolunteerSimulationOnlyOneAdmissionCanBeAccepted(t *testing.T) {
	now := time.Date(2026, 9, 21, 9, 0, 0, 0, time.UTC)
	store := &volunteerSimulationTestStore{}
	service := simulationService(store, now)
	prepareVolunteerSimulation(t, service)
	first := submitSimulationChoice(t, service, "北京大学")
	second := submitSimulationChoice(t, service, "上海交通大学")
	for _, choiceID := range []string{first.ID, second.ID} {
		if _, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "interview-notice-"+choiceID, VolunteerSimulationAction{Action: "interview_notice", ChoiceID: choiceID}); err != nil {
			t.Fatal(err)
		}
		if _, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "interview-accept-"+choiceID, VolunteerSimulationAction{Action: "respond_interview", ChoiceID: choiceID, Response: "accept"}); err != nil {
			t.Fatal(err)
		}
		if _, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "admission-notice-"+choiceID, VolunteerSimulationAction{Action: "admission_notice", ChoiceID: choiceID}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "admission-accept-first", VolunteerSimulationAction{Action: "respond_admission", ChoiceID: first.ID, Response: "accept"}); err != nil {
		t.Fatal(err)
	}
	_, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "admission-accept-second", VolunteerSimulationAction{Action: "respond_admission", ChoiceID: second.ID, Response: "accept"})
	var conflict VolunteerSimulationConflictError
	if !errors.As(err, &conflict) || conflict.Code != "admission_already_accepted" {
		t.Fatalf("second admission accepted: %v", err)
	}
	doc, readErr := service.OwnVolunteerSimulation(context.Background(), "student-1")
	if readErr != nil || doc.Choices[0].Status != "admission_accepted" || doc.Choices[1].Status == "admission_accepted" {
		t.Fatalf("unexpected admission state: %+v err=%v", doc.Choices, readErr)
	}
}

func TestVolunteerSimulationLegacyPlanStaysVisibleAndEditable(t *testing.T) {
	store := &volunteerSimulationTestStore{body: []byte(`{"title":"2027届志愿模拟","choices":[{"institution":"北京大学","college":"计算机学院","program":"计算机技术"}]}`)}
	service := simulationService(store, time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC))
	doc, err := service.OwnVolunteerSimulation(context.Background(), "student-1")
	if err != nil || len(doc.Choices) != 1 || doc.Choices[0].ID == "" || doc.Choices[0].Institution != "北京大学" || doc.Choices[0].UnlockAt != "" {
		t.Fatalf("legacy plan was not migrated readably: %+v err=%v", doc, err)
	}
	prepareVolunteerSimulation(t, service)
	updated := simulationChoice("北京大学")
	updated.College = "计算机学院（更新）"
	if _, err := service.ApplyVolunteerSimulationAction(context.Background(), "student-1", "update-legacy", VolunteerSimulationAction{Action: "submit_choice", ChoiceID: doc.Choices[0].ID, Choice: updated}); err != nil {
		t.Fatalf("legacy choice could not be edited: %v", err)
	}
	persisted, err := service.OwnVolunteerSimulation(context.Background(), "student-1")
	if err != nil || persisted.SchemaVersion != 2 || persisted.Choices[0].College != "计算机学院（更新）" {
		data, _ := json.Marshal(persisted)
		t.Fatalf("updated document=%s err=%v", data, err)
	}
}
