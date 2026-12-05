package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// VolunteerSimulationConflictError carries a stable machine-readable reason for
// an official-application rule violation. UnlockAt is set only for choice locks.
type VolunteerSimulationConflictError struct {
	Code     string
	Message  string
	UnlockAt string
}

func (e VolunteerSimulationConflictError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "volunteer simulation conflict: " + e.Code
}

type QualificationInfo struct {
	Eligible  bool `json:"eligible"`
	Confirmed bool `json:"confirmed"`
}

type PersonalBasic struct {
	Name        string `json:"name"`
	Gender      string `json:"gender"`
	BirthDate   string `json:"birth_date"`
	Institution string `json:"institution"`
	Major       string `json:"major"`
	Grade       string `json:"grade"`
}

type PhotoInfo struct {
	URL string `json:"url"`
}

type HouseholdInfo struct {
	Province string `json:"province"`
	City     string `json:"city"`
	Address  string `json:"address"`
}

type StudyWorkInfo struct {
	School         string `json:"school"`
	Major          string `json:"major"`
	Rank           string `json:"rank"`
	WorkExperience string `json:"work_experience"`
}

type EnrollmentInfo struct {
	StudentID          string `json:"student_id"`
	Level              string `json:"level"`
	EnrollmentYear     int    `json:"enrollment_year"`
	ExpectedGraduation string `json:"expected_graduation"`
}

type ContactInfo struct {
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`
}

type MilitaryInfo struct {
	Status       string `json:"status"`
	ServiceYears string `json:"service_years"`
}

type OtherInfo struct {
	Notes string `json:"notes"`
}

type PersonalInfo struct {
	Basic      PersonalBasic  `json:"basic"`
	Photo      PhotoInfo      `json:"photo"`
	Household  HouseholdInfo  `json:"household"`
	StudyWork  StudyWorkInfo  `json:"study_work"`
	Enrollment EnrollmentInfo `json:"enrollment"`
	Contact    ContactInfo    `json:"contact"`
	Military   MilitaryInfo   `json:"military"`
	Other      OtherInfo      `json:"other"`
}

type FeeInfo struct {
	Amount int    `json:"amount"`
	Paid   bool   `json:"paid"`
	PaidAt string `json:"paid_at"`
}

type SimulationChoice struct {
	ID                string `json:"id"`
	Province          string `json:"province"`
	Institution       string `json:"institution"`
	Level             string `json:"level"`
	College           string `json:"college"`
	Program           string `json:"program"`
	StudyMode         string `json:"study_mode"`
	ResearchDirection string `json:"research_direction"`
	Advisor           string `json:"advisor"`
	Status            string `json:"status"`
	SubmittedAt       string `json:"submitted_at"`
	UnlockAt          string `json:"unlock_at"`
}

type SimulationNotice struct {
	ID          string `json:"id"`
	ChoiceID    string `json:"choice_id"`
	Institution string `json:"institution"`
	College     string `json:"college"`
	Program     string `json:"program"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

type SimulationMessage struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	CreatedAt string `json:"created_at"`
}

type VolunteerSimulationDocument struct {
	SchemaVersion    int                 `json:"schema_version"`
	Title            string              `json:"title"`
	Qualification    QualificationInfo   `json:"qualification"`
	Acknowledged     bool                `json:"acknowledged"`
	PersonalInfo     PersonalInfo        `json:"personal_info"`
	Fee              FeeInfo             `json:"fee"`
	Choices          []SimulationChoice  `json:"choices"`
	InterviewNotices []SimulationNotice  `json:"interview_notices"`
	AdmissionNotices []SimulationNotice  `json:"admission_notices"`
	Messages         []SimulationMessage `json:"messages"`
}

type VolunteerSimulationAction struct {
	Action       string           `json:"action"`
	ChoiceID     string           `json:"choice_id"`
	Choice       SimulationChoice `json:"choice"`
	PersonalInfo PersonalInfo     `json:"personal_info"`
	Response     string           `json:"response"`
}

type volunteerSimulationStore interface {
	OwnVolunteerPlan(context.Context, string) ([]byte, error)
	UpdateVolunteerSystem(context.Context, string, string, string, string, func([]byte) ([]byte, error)) (string, int, error)
}

func defaultVolunteerSimulation() VolunteerSimulationDocument {
	return VolunteerSimulationDocument{
		SchemaVersion: 2, Title: "我的推免志愿",
		Qualification: QualificationInfo{Eligible: true},
		Fee:           FeeInfo{Amount: 100}, Choices: []SimulationChoice{},
		InterviewNotices: []SimulationNotice{}, AdmissionNotices: []SimulationNotice{}, Messages: []SimulationMessage{},
	}
}

func (n N3) simulationNow() time.Time {
	if n.Now != nil {
		return n.Now().UTC()
	}
	return time.Now().UTC()
}

func normalizeSimulationChoice(choice SimulationChoice, index int) SimulationChoice {
	if choice.ID == "" {
		choice.ID = fmt.Sprintf("legacy-%d", index+1)
	}
	if choice.Level == "" {
		choice.Level = "硕士"
	}
	if choice.College == "" {
		choice.College = "不区分院系所"
	}
	if choice.StudyMode == "" {
		choice.StudyMode = "全日制"
	}
	if choice.ResearchDirection == "" {
		choice.ResearchDirection = "不区分研究方向"
	}
	if choice.Advisor == "" {
		choice.Advisor = "不区分导师"
	}
	if choice.Status == "" {
		choice.Status = "waiting_interview"
	}
	return choice
}

func normalizeVolunteerSimulation(raw []byte) (VolunteerSimulationDocument, error) {
	doc := defaultVolunteerSimulation()
	if len(raw) == 0 {
		return doc, nil
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return doc, errors.New("invalid stored volunteer simulation")
	}
	doc.SchemaVersion = 2
	if doc.Title == "" {
		doc.Title = "我的推免志愿"
	}
	if !doc.Qualification.Eligible {
		doc.Qualification.Eligible = true
	}
	if doc.Fee.Amount == 0 {
		doc.Fee.Amount = 100
	}
	for index := range doc.Choices {
		doc.Choices[index] = normalizeSimulationChoice(doc.Choices[index], index)
	}
	if doc.Choices == nil {
		doc.Choices = []SimulationChoice{}
	}
	if doc.InterviewNotices == nil {
		doc.InterviewNotices = []SimulationNotice{}
	}
	if doc.AdmissionNotices == nil {
		doc.AdmissionNotices = []SimulationNotice{}
	}
	if doc.Messages == nil {
		doc.Messages = []SimulationMessage{}
	}
	return doc, nil
}

func (n N3) OwnVolunteerSimulation(ctx context.Context, owner string) (VolunteerSimulationDocument, error) {
	store, ok := n.Store.(volunteerSimulationStore)
	if !ok {
		return VolunteerSimulationDocument{}, errors.New("volunteer simulation store unavailable")
	}
	raw, err := store.OwnVolunteerPlan(ctx, owner)
	if errors.Is(err, ErrN3NotFound) {
		return defaultVolunteerSimulation(), nil
	}
	if err != nil {
		return VolunteerSimulationDocument{}, err
	}
	return normalizeVolunteerSimulation(raw)
}

func personalInfoComplete(info PersonalInfo) bool {
	required := []string{
		info.Basic.Name, info.Basic.Institution, info.Basic.Major,
		info.Household.Province, info.StudyWork.School,
		info.Enrollment.StudentID, info.Enrollment.Level,
		info.Contact.Phone, info.Contact.Email,
	}
	for _, value := range required {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	return info.Enrollment.EnrollmentYear >= 2000 && info.Enrollment.EnrollmentYear <= 2100
}

func validatePersonalInfoBounds(info PersonalInfo) bool {
	values := []string{
		info.Basic.Name, info.Basic.Gender, info.Basic.BirthDate, info.Basic.Institution, info.Basic.Major, info.Basic.Grade,
		info.Photo.URL, info.Household.Province, info.Household.City, info.Household.Address,
		info.StudyWork.School, info.StudyWork.Major, info.StudyWork.Rank, info.StudyWork.WorkExperience,
		info.Enrollment.StudentID, info.Enrollment.Level, info.Enrollment.ExpectedGraduation,
		info.Contact.Phone, info.Contact.Email, info.Contact.Address, info.Military.Status, info.Military.ServiceYears, info.Other.Notes,
	}
	for _, value := range values {
		if utf8Length(value) > 2048 {
			return false
		}
	}
	return utf8Length(info.Other.Notes) <= 2000
}

func validateSimulationChoice(choice SimulationChoice) bool {
	required := []string{choice.Province, choice.Institution, choice.Level, choice.College, choice.Program, choice.StudyMode}
	for _, value := range required {
		if strings.TrimSpace(value) == "" || utf8Length(value) > 120 {
			return false
		}
	}
	return utf8Length(choice.ResearchDirection) <= 120 && utf8Length(choice.Advisor) <= 120
}

func simulationChoiceActive(status string) bool {
	switch status {
	case "waiting_interview", "interview_sent", "interview_confirmed", "admission_pending":
		return true
	default:
		return false
	}
}

func activeSimulationChoices(doc VolunteerSimulationDocument) int {
	count := 0
	for _, choice := range doc.Choices {
		if simulationChoiceActive(choice.Status) {
			count++
		}
	}
	return count
}

func simulationChoiceIndex(doc VolunteerSimulationDocument, id string) int {
	for index := range doc.Choices {
		if doc.Choices[index].ID == id {
			return index
		}
	}
	return -1
}

func pendingSimulationNotice(notices []SimulationNotice, choiceID string) int {
	for index := range notices {
		if notices[index].ChoiceID == choiceID && notices[index].Status == "pending" {
			return index
		}
	}
	return -1
}

func simulationConflict(code, message string) error {
	return VolunteerSimulationConflictError{Code: code, Message: message}
}

func (n N3) simulationMessage(doc *VolunteerSimulationDocument, text string) error {
	id, err := randomID()
	if err != nil {
		return err
	}
	doc.Messages = append(doc.Messages, SimulationMessage{ID: id, Text: "演练：" + text, CreatedAt: n.simulationNow().Format(time.RFC3339)})
	return nil
}

func (n N3) simulationNotice(doc *VolunteerSimulationDocument, choice SimulationChoice) (SimulationNotice, error) {
	id, err := randomID()
	if err != nil {
		return SimulationNotice{}, err
	}
	return SimulationNotice{ID: id, ChoiceID: choice.ID, Institution: choice.Institution, College: choice.College, Program: choice.Program, Status: "pending", CreatedAt: n.simulationNow().Format(time.RFC3339)}, nil
}

func (n N3) simulationPrerequisitesReady(doc VolunteerSimulationDocument) bool {
	return doc.Qualification.Eligible && doc.Qualification.Confirmed && doc.Acknowledged && personalInfoComplete(doc.PersonalInfo) && doc.Fee.Paid
}

func (n N3) ApplyVolunteerSimulationAction(ctx context.Context, owner, key string, action VolunteerSimulationAction) (VolunteerSimulationDocument, error) {
	store, ok := n.Store.(volunteerSimulationStore)
	if !ok {
		return VolunteerSimulationDocument{}, errors.New("volunteer simulation store unavailable")
	}
	var result VolunteerSimulationDocument
	payload, err := json.Marshal(action)
	if err != nil {
		return VolunteerSimulationDocument{}, err
	}
	id, err := randomID()
	if err != nil {
		return VolunteerSimulationDocument{}, err
	}
	applied := false
	_, _, err = store.UpdateVolunteerSystem(ctx, owner, key, digest(payload), id, func(raw []byte) ([]byte, error) {
		applied = true
		doc, err := normalizeVolunteerSimulation(raw)
		if err != nil {
			return nil, err
		}
		now := n.simulationNow()
		nowText := now.Format(time.RFC3339)
		switch action.Action {
		case "confirm_qualification":
			if !doc.Qualification.Eligible {
				return nil, simulationConflict("qualification_unavailable", "当前账号没有可确认的推免资格")
			}
			doc.Qualification.Confirmed = true
		case "acknowledge":
			doc.Acknowledged = true
		case "save_personal_info":
			if !validatePersonalInfoBounds(action.PersonalInfo) {
				return nil, errors.New("personal info exceeds field bounds")
			}
			doc.PersonalInfo = action.PersonalInfo
		case "pay_fee":
			doc.Fee.Paid = true
			doc.Fee.PaidAt = nowText
		case "submit_choice":
			if !n.simulationPrerequisitesReady(doc) {
				return nil, simulationConflict("prerequisites_incomplete", "请先确认资格、阅读注意事项、补全个人信息并完成演练交费")
			}
			for _, existing := range doc.Choices {
				if existing.Status == "admission_accepted" {
					return nil, simulationConflict("admission_already_accepted", "已接受待录取通知，不能再填报新志愿")
				}
			}
			choice := normalizeSimulationChoice(action.Choice, len(doc.Choices))
			if !validateSimulationChoice(choice) {
				return nil, errors.New("invalid volunteer choice")
			}
			index := simulationChoiceIndex(doc, action.ChoiceID)
			if action.ChoiceID == "" {
				if activeSimulationChoices(doc) >= 3 {
					return nil, simulationConflict("choice_limit", "最多填报 3 个平行志愿")
				}
				for _, existing := range doc.Choices {
					if simulationChoiceActive(existing.Status) && existing.Institution == choice.Institution && existing.College == choice.College && existing.Program == choice.Program {
						return nil, simulationConflict("duplicate_choice", "该院校、院系所和专业已在志愿中")
					}
				}
				id, idErr := randomID()
				if idErr != nil {
					return nil, idErr
				}
				choice.ID = id
				choice.Status = "waiting_interview"
				choice.SubmittedAt = nowText
				choice.UnlockAt = now.Add(48 * time.Hour).Format(time.RFC3339)
				doc.Choices = append(doc.Choices, choice)
				index = len(doc.Choices) - 1
			} else {
				if index < 0 || !simulationChoiceActive(doc.Choices[index].Status) {
					return nil, simulationConflict("choice_not_editable", "该志愿当前不可修改")
				}
				if doc.Choices[index].UnlockAt != "" {
					unlock, parseErr := time.Parse(time.RFC3339, doc.Choices[index].UnlockAt)
					if parseErr == nil && now.Before(unlock) {
						return nil, VolunteerSimulationConflictError{Code: "choice_locked", Message: "该志愿仍在 48 小时锁定期", UnlockAt: doc.Choices[index].UnlockAt}
					}
				}
				choice.ID = doc.Choices[index].ID
				choice.Status = "waiting_interview"
				choice.SubmittedAt = nowText
				choice.UnlockAt = now.Add(48 * time.Hour).Format(time.RFC3339)
				doc.Choices[index] = choice
			}
			if err := n.simulationMessage(&doc, "已提交 "+choice.Institution+" 的志愿，提交后 48 小时内不可修改"); err != nil {
				return nil, err
			}
		case "withdraw_choice":
			index := simulationChoiceIndex(doc, action.ChoiceID)
			if index < 0 || !simulationChoiceActive(doc.Choices[index].Status) {
				return nil, simulationConflict("choice_not_editable", "该志愿当前不可撤销")
			}
			choice := &doc.Choices[index]
			if choice.UnlockAt != "" {
				unlock, parseErr := time.Parse(time.RFC3339, choice.UnlockAt)
				if parseErr == nil && now.Before(unlock) {
					return nil, VolunteerSimulationConflictError{Code: "choice_locked", Message: "该志愿仍在 48 小时锁定期", UnlockAt: choice.UnlockAt}
				}
			}
			choice.Status = "withdrawn"
			choice.UnlockAt = ""
			if err := n.simulationMessage(&doc, "已撤销 "+choice.Institution+" 的志愿"); err != nil {
				return nil, err
			}
		case "interview_notice":
			index := simulationChoiceIndex(doc, action.ChoiceID)
			if index < 0 || doc.Choices[index].Status != "waiting_interview" {
				return nil, simulationConflict("invalid_transition", "当前状态不能发送复试通知")
			}
			doc.Choices[index].Status = "interview_sent"
			notice, noticeErr := n.simulationNotice(&doc, doc.Choices[index])
			if noticeErr != nil {
				return nil, noticeErr
			}
			doc.InterviewNotices = append(doc.InterviewNotices, notice)
			if err := n.simulationMessage(&doc, doc.Choices[index].Institution+" 发来复试通知，请确认是否参加"); err != nil {
				return nil, err
			}
		case "respond_interview":
			choiceIndex := simulationChoiceIndex(doc, action.ChoiceID)
			noticeIndex := pendingSimulationNotice(doc.InterviewNotices, action.ChoiceID)
			if choiceIndex < 0 || noticeIndex < 0 || doc.Choices[choiceIndex].Status != "interview_sent" {
				return nil, simulationConflict("invalid_transition", "没有可回复的复试通知")
			}
			switch action.Response {
			case "accept":
				doc.Choices[choiceIndex].Status = "interview_confirmed"
				doc.InterviewNotices[noticeIndex].Status = "accepted"
			case "reject":
				doc.Choices[choiceIndex].Status = "interview_rejected"
				doc.Choices[choiceIndex].UnlockAt = ""
				doc.InterviewNotices[noticeIndex].Status = "rejected"
			default:
				return nil, errors.New("invalid interview response")
			}
			if err := n.simulationMessage(&doc, "已处理 "+doc.Choices[choiceIndex].Institution+" 的复试通知"); err != nil {
				return nil, err
			}
		case "admission_notice":
			index := simulationChoiceIndex(doc, action.ChoiceID)
			if index < 0 || doc.Choices[index].Status != "interview_confirmed" {
				return nil, simulationConflict("invalid_transition", "当前状态不能发送待录取通知")
			}
			doc.Choices[index].Status = "admission_pending"
			notice, noticeErr := n.simulationNotice(&doc, doc.Choices[index])
			if noticeErr != nil {
				return nil, noticeErr
			}
			doc.AdmissionNotices = append(doc.AdmissionNotices, notice)
			if err := n.simulationMessage(&doc, doc.Choices[index].Institution+" 发来待录取通知，请确认是否接受"); err != nil {
				return nil, err
			}
		case "respond_admission":
			if action.Response == "accept" {
				for _, existing := range doc.Choices {
					if existing.Status == "admission_accepted" && existing.ID != action.ChoiceID {
						return nil, simulationConflict("admission_already_accepted", "已经接受过一条待录取通知")
					}
				}
			}
			choiceIndex := simulationChoiceIndex(doc, action.ChoiceID)
			noticeIndex := pendingSimulationNotice(doc.AdmissionNotices, action.ChoiceID)
			if choiceIndex < 0 || noticeIndex < 0 || doc.Choices[choiceIndex].Status != "admission_pending" {
				return nil, simulationConflict("invalid_transition", "没有可回复的待录取通知")
			}
			switch action.Response {
			case "accept":
				for _, existing := range doc.Choices {
					if existing.Status == "admission_accepted" {
						return nil, simulationConflict("admission_already_accepted", "已经接受过一条待录取通知")
					}
				}
				doc.Choices[choiceIndex].Status = "admission_accepted"
				doc.AdmissionNotices[noticeIndex].Status = "accepted"
				for index := range doc.Choices {
					if index != choiceIndex && simulationChoiceActive(doc.Choices[index].Status) {
						doc.Choices[index].Status = "closed"
					}
				}
				for index := range doc.AdmissionNotices {
					if index != noticeIndex && doc.AdmissionNotices[index].Status == "pending" {
						doc.AdmissionNotices[index].Status = "closed"
					}
				}
			case "reject":
				doc.Choices[choiceIndex].Status = "admission_rejected"
				doc.Choices[choiceIndex].UnlockAt = ""
				doc.AdmissionNotices[noticeIndex].Status = "rejected"
			default:
				return nil, errors.New("invalid admission response")
			}
			if err := n.simulationMessage(&doc, "已处理 "+doc.Choices[choiceIndex].Institution+" 的待录取通知"); err != nil {
				return nil, err
			}
		case "institution_rejection":
			index := simulationChoiceIndex(doc, action.ChoiceID)
			if index < 0 || !simulationChoiceActive(doc.Choices[index].Status) {
				return nil, simulationConflict("invalid_transition", "当前状态不能执行招生单位拒绝")
			}
			doc.Choices[index].Status = "institution_rejected"
			doc.Choices[index].UnlockAt = ""
			for index := range doc.InterviewNotices {
				if doc.InterviewNotices[index].ChoiceID == action.ChoiceID && doc.InterviewNotices[index].Status == "pending" {
					doc.InterviewNotices[index].Status = "closed"
				}
			}
			for index := range doc.AdmissionNotices {
				if doc.AdmissionNotices[index].ChoiceID == action.ChoiceID && doc.AdmissionNotices[index].Status == "pending" {
					doc.AdmissionNotices[index].Status = "closed"
				}
			}
			if err := n.simulationMessage(&doc, doc.Choices[index].Institution+" 已拒绝该志愿，名额已释放，可重新填报"); err != nil {
				return nil, err
			}
		default:
			return nil, errors.New("unknown volunteer simulation action")
		}
		result = doc
		return json.Marshal(doc)
	})
	if err != nil {
		return VolunteerSimulationDocument{}, err
	}
	if !applied {
		raw, readErr := store.OwnVolunteerPlan(ctx, owner)
		if readErr != nil {
			return VolunteerSimulationDocument{}, readErr
		}
		return normalizeVolunteerSimulation(raw)
	}
	return result, nil
}
