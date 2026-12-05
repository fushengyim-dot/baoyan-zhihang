package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"group-platform/internal/repository"
)

type teacherOverviewTestStore struct {
	repository.N3Store
	snapshots []repository.TeacherVolunteerSnapshot
}

func (s *teacherOverviewTestStore) TeacherVolunteerSnapshots(context.Context, int) ([]repository.TeacherVolunteerSnapshot, error) {
	return s.snapshots, nil
}

func (s *teacherOverviewTestStore) TeacherVolunteerSnapshot(_ context.Context, studentID string) (repository.TeacherVolunteerSnapshot, error) {
	for _, item := range s.snapshots {
		if item.StudentID == studentID {
			return item, nil
		}
	}
	return repository.TeacherVolunteerSnapshot{}, repository.ErrNotFound
}

func overviewDocument(t *testing.T, mutate func(*VolunteerSimulationDocument)) []byte {
	t.Helper()
	doc := defaultVolunteerSimulation()
	doc.PersonalInfo = completePersonalInfo()
	if mutate != nil {
		mutate(&doc)
	}
	body, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestTeacherOverviewAggregatesWithoutCredentials(t *testing.T) {
	updated := time.Date(2026, 9, 24, 6, 0, 0, 0, time.UTC)
	store := &teacherOverviewTestStore{snapshots: []repository.TeacherVolunteerSnapshot{
		{StudentID: "student-a", Username: "demo01", Version: 4, UpdatedAt: updated, Document: overviewDocument(t, func(doc *VolunteerSimulationDocument) {
			doc.Qualification.Confirmed = true
			doc.Fee.Paid = true
			doc.Choices = []SimulationChoice{
				{Institution: "北京大学", Status: "admission_accepted"},
				{Institution: "上海交通大学", Status: "institution_rejected"},
			}
			doc.InterviewNotices = []SimulationNotice{{Status: "accepted"}}
			doc.AdmissionNotices = []SimulationNotice{{Status: "pending"}}
		})},
		{StudentID: "student-b", Username: "demo02", Version: 1, UpdatedAt: updated, Document: overviewDocument(t, nil)},
	}}
	overview, err := N3{Store: store}.TeacherVolunteerOverview(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if overview.Summary.Students != 2 || overview.Summary.QualificationConfirmed != 1 || overview.Summary.FeePaid != 1 {
		t.Fatalf("unexpected summary: %+v", overview.Summary)
	}
	if overview.Summary.ProfileComplete != 2 || overview.Summary.ActiveChoices != 0 {
		t.Fatalf("profile or active count wrong: %+v", overview.Summary)
	}
	if overview.Summary.PendingNotices != 1 || overview.Summary.AcceptedAdmissions != 1 {
		t.Fatalf("notice counters wrong: %+v", overview.Summary)
	}
	if overview.Summary.ChoiceLimit != 3 {
		t.Fatalf("choice limit=%d", overview.Summary.ChoiceLimit)
	}
	if overview.Students[0].AcceptedInstitution != "北京大学" || overview.Students[0].Stage != "admission_accepted" {
		t.Fatalf("accepted row wrong: %+v", overview.Students[0])
	}
	if overview.Students[0].StageLabel != "已接受待录取" || overview.Students[1].StageLabel != "未开始" {
		t.Fatalf("stage labels wrong: %+v", overview.Students)
	}
	body, err := json.Marshal(overview)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"password", "password_hash", "idempotency"} {
		if strings.Contains(strings.ToLower(string(body)), forbidden) {
			t.Fatalf("overview leaked %q", forbidden)
		}
	}
}

func TestTeacherDetailCapsMessagesAndReportsMissingStudent(t *testing.T) {
	doc := overviewDocument(t, func(doc *VolunteerSimulationDocument) {
		for index := 0; index < 30; index++ {
			doc.Messages = append(doc.Messages, SimulationMessage{ID: fmt.Sprint(index), Text: fmt.Sprintf("第%d条", index)})
		}
	})
	store := &teacherOverviewTestStore{snapshots: []repository.TeacherVolunteerSnapshot{{StudentID: "student-a", Username: "demo01", Version: 1, UpdatedAt: time.Now(), Document: doc}}}
	n3 := N3{Store: store}
	row, err := n3.TeacherVolunteerDetail(context.Background(), "student-a")
	if err != nil {
		t.Fatal(err)
	}
	if row.Document == nil || len(row.Document.Messages) != teacherMessagePreview {
		t.Fatalf("messages not capped: %+v", row.Document)
	}
	if row.Document.Messages[0].Text != "第10条" {
		t.Fatalf("kept wrong message window: %+v", row.Document.Messages[0])
	}
	if row.ProfileComplete != true || row.Name != "演示学生" {
		t.Fatalf("row projection wrong: %+v", row)
	}
	if _, err := n3.TeacherVolunteerDetail(context.Background(), "student-missing"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("missing student err=%v", err)
	}
}

func TestTeacherOverviewRejectsMissingStore(t *testing.T) {
	if _, err := (N3{}).TeacherVolunteerOverview(context.Background()); err == nil {
		t.Fatal("expected an error without a store")
	}
}

// The production wiring wraps the MySQL adapter in AccountSessionStore, so the
// dashboard must survive that wrapper instead of failing the type assertion.
func TestAccountSessionStoreForwardsTeacherVolunteerSnapshots(t *testing.T) {
	store := AccountSessionStore{N3Store: &teacherOverviewTestStore{snapshots: []repository.TeacherVolunteerSnapshot{{
		StudentID: "stu-1", Username: "demo01", Version: 2, UpdatedAt: time.Now(), Document: overviewDocument(t, nil),
	}}}}
	n := N3{Store: store, Now: func() time.Time { return time.Date(2026, 9, 21, 1, 30, 0, 0, time.UTC)}}
	overview, err := n.TeacherVolunteerOverview(context.Background())
	if err != nil {
		t.Fatalf("overview through AccountSessionStore: %v", err)
	}
	if len(overview.Students) != 1 || overview.Students[0].StudentID != "stu-1" {
		t.Fatalf("unexpected rows: %+v", overview.Students)
	}
	detail, err := n.TeacherVolunteerDetail(context.Background(), "stu-1")
	if err != nil || detail.Document == nil {
		t.Fatalf("detail through AccountSessionStore: %v %+v", err, detail)
	}
}
