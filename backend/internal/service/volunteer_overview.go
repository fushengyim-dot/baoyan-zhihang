package service

import (
	"context"
	"errors"
	"time"

	"group-platform/internal/repository"
)

// The teacher dashboard is a read-only projection of the same volunteer
// simulation document students edit. It never exposes credentials or allows
// writes, and an unreadable document degrades to an empty-but-labelled row.

const (
	teacherVolunteerLimit   = 50
	teacherMessagePreview   = 20
	simulationChoiceCeiling = 3
)

var simulationActiveStatuses = map[string]bool{
	"waiting_interview": true, "interview_sent": true, "interview_confirmed": true, "admission_pending": true,
}

var simulationStageLabels = []struct{ key, label string }{
	{"not_started", "未开始"},
	{"in_progress", "填报中"},
	{"admission_accepted", "已接受待录取"},
	{"closed", "流程已结束"},
}

// TeacherVolunteerRow is one student's read-only dashboard row.
type TeacherVolunteerRow struct {
	StudentID              string `json:"student_id"`
	Username               string `json:"username"`
	Name                   string `json:"name"`
	Institution            string `json:"institution"`
	Major                  string `json:"major"`
	Version                int    `json:"version"`
	UpdatedAt              string `json:"updated_at"`
	QualificationConfirmed bool   `json:"qualification_confirmed"`
	ProfileComplete        bool   `json:"profile_complete"`
	FeePaid                bool   `json:"fee_paid"`
	ActiveChoices          int    `json:"active_choices"`
	ChoiceLimit            int    `json:"choice_limit"`
	AcceptedInstitution    string `json:"accepted_institution"`
	PendingNotices         int    `json:"pending_notices"`
	Stage                  string `json:"stage"`
	StageLabel             string `json:"stage_label"`
	Document               *VolunteerSimulationDocument `json:"document,omitempty"`
}

// TeacherVolunteerSummary aggregates the dashboard header counters.
type TeacherVolunteerSummary struct {
	Students              int    `json:"students"`
	QualificationConfirmed int   `json:"qualification_confirmed"`
	ProfileComplete       int    `json:"profile_complete"`
	FeePaid               int    `json:"fee_paid"`
	ActiveChoices         int    `json:"active_choices"`
	PendingNotices        int    `json:"pending_notices"`
	AcceptedAdmissions    int    `json:"accepted_admissions"`
	ChoiceLimit           int    `json:"choice_limit"`
	GeneratedAt           string `json:"generated_at"`
}

// TeacherVolunteerOverview is the dashboard payload: counters plus rows.
type TeacherVolunteerOverview struct {
	Summary  TeacherVolunteerSummary `json:"summary"`
	Students []TeacherVolunteerRow   `json:"students"`
}

func simulationProfileComplete(doc VolunteerSimulationDocument) bool {
	basic, study, contact, household := doc.PersonalInfo.Basic, doc.PersonalInfo.StudyWork, doc.PersonalInfo.Contact, doc.PersonalInfo.Household
	return basic.Name != "" && basic.Institution != "" && basic.Major != "" &&
		study.School != "" && contact.Phone != "" && contact.Email != "" &&
		household.Province != "" && doc.PersonalInfo.Enrollment.StudentID != ""
}

func simulationPendingNotices(doc VolunteerSimulationDocument) int {
	pending := 0
	for _, notice := range doc.InterviewNotices {
		if notice.Status == "pending" {
			pending++
		}
	}
	for _, notice := range doc.AdmissionNotices {
		if notice.Status == "pending" {
			pending++
		}
	}
	return pending
}

func simulationStage(doc VolunteerSimulationDocument) (string, string) {
	stage := "not_started"
	switch {
	case doc.Qualification.Confirmed || len(doc.Choices) > 0 || doc.Fee.Paid:
		stage = "in_progress"
	}
	for _, choice := range doc.Choices {
		if choice.Status == "admission_accepted" {
			stage = "admission_accepted"
		}
	}
	if stage == "in_progress" && len(doc.Choices) > 0 {
		open := false
		for _, choice := range doc.Choices {
			if simulationActiveStatuses[choice.Status] {
				open = true
			}
		}
		if !open {
			stage = "closed"
		}
	}
	for _, item := range simulationStageLabels {
		if item.key == stage {
			return stage, item.label
		}
	}
	return stage, stage
}

func teacherVolunteerRow(snapshot teacherSnapshot) TeacherVolunteerRow {
	doc := snapshot.document
	row := TeacherVolunteerRow{
		StudentID: snapshot.studentID, Username: snapshot.username,
		Name: doc.PersonalInfo.Basic.Name, Institution: doc.PersonalInfo.Basic.Institution,
		Major: doc.PersonalInfo.Basic.Major, Version: snapshot.version,
		UpdatedAt: snapshot.updatedAt.UTC().Format(time.RFC3339),
		QualificationConfirmed: doc.Qualification.Confirmed,
		ProfileComplete:        simulationProfileComplete(doc),
		FeePaid:                doc.Fee.Paid,
		ChoiceLimit:            simulationChoiceCeiling,
		PendingNotices:         simulationPendingNotices(doc),
	}
	for _, choice := range doc.Choices {
		if simulationActiveStatuses[choice.Status] {
			row.ActiveChoices++
		}
		if choice.Status == "admission_accepted" {
			row.AcceptedInstitution = choice.Institution
		}
	}
	row.Stage, row.StageLabel = simulationStage(doc)
	return row
}

type teacherSnapshot struct {
	studentID string
	username  string
	version   int
	updatedAt time.Time
	document  VolunteerSimulationDocument
}

func (n N3) teacherSnapshots(ctx context.Context, limit int) ([]teacherSnapshot, error) {
	store, ok := n.Store.(repository.TeacherVolunteerOverviewStore)
	if !ok {
		return nil, errors.New("teacher volunteer overview store unavailable")
	}
	items, err := store.TeacherVolunteerSnapshots(ctx, limit)
	if err != nil {
		return nil, err
	}
	snapshots := make([]teacherSnapshot, 0, len(items))
	for _, item := range items {
		doc, normErr := normalizeVolunteerSimulation(item.Document)
		if normErr != nil {
			doc = defaultVolunteerSimulation()
		}
		snapshots = append(snapshots, teacherSnapshot{studentID: item.StudentID, username: item.Username, version: item.Version, updatedAt: item.UpdatedAt, document: doc})
	}
	return snapshots, nil
}

// TeacherVolunteerOverview returns read-only counters and rows for the teacher dashboard.
func (n N3) TeacherVolunteerOverview(ctx context.Context) (TeacherVolunteerOverview, error) {
	snapshots, err := n.teacherSnapshots(ctx, teacherVolunteerLimit)
	if err != nil {
		return TeacherVolunteerOverview{}, err
	}
	out := TeacherVolunteerOverview{Students: make([]TeacherVolunteerRow, 0, len(snapshots))}
	out.Summary.ChoiceLimit = simulationChoiceCeiling
	out.Summary.GeneratedAt = n.simulationNow().Format(time.RFC3339)
	for _, snapshot := range snapshots {
		row := teacherVolunteerRow(snapshot)
		out.Students = append(out.Students, row)
		out.Summary.Students++
		out.Summary.ActiveChoices += row.ActiveChoices
		out.Summary.PendingNotices += row.PendingNotices
		if row.QualificationConfirmed {
			out.Summary.QualificationConfirmed++
		}
		if row.ProfileComplete {
			out.Summary.ProfileComplete++
		}
		if row.FeePaid {
			out.Summary.FeePaid++
		}
		if row.Stage == "admission_accepted" {
			out.Summary.AcceptedAdmissions++
		}
	}
	return out, nil
}

// TeacherVolunteerDetail returns one student's full read-only simulation document.
// Messages are capped so a long diary cannot turn the dashboard into a dump.
func (n N3) TeacherVolunteerDetail(ctx context.Context, studentID string) (TeacherVolunteerRow, error) {
	store, ok := n.Store.(repository.TeacherVolunteerOverviewStore)
	if !ok {
		return TeacherVolunteerRow{}, errors.New("teacher volunteer overview store unavailable")
	}
	item, err := store.TeacherVolunteerSnapshot(ctx, studentID)
	if err != nil {
		return TeacherVolunteerRow{}, err
	}
	doc, normErr := normalizeVolunteerSimulation(item.Document)
	if normErr != nil {
		doc = defaultVolunteerSimulation()
	}
	if len(doc.Messages) > teacherMessagePreview {
		doc.Messages = doc.Messages[len(doc.Messages)-teacherMessagePreview:]
	}
	row := teacherVolunteerRow(teacherSnapshot{studentID: item.StudentID, username: item.Username, version: item.Version, updatedAt: item.UpdatedAt, document: doc})
	row.Document = &doc
	return row, nil
}
