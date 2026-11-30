package repository

import (
	"context"
	"time"
)

// PublicInformation contains only fields available to anonymous readers.
type PublicInformation struct {
	ID                    string    `json:"id"`
	InstitutionName       string    `json:"institution_name"`
	InstitutionAliases    []string  `json:"institution_aliases"`
	CollegeNames          []string  `json:"college_names"`
	CollegeAliases        []string  `json:"college_aliases"`
	Title                 string    `json:"title"`
	Body                  string    `json:"body"`
	ExpectedPublicationOn *string   `json:"expected_publication_on"`
	SourceTitle           string    `json:"source_title"`
	SourcePublishedOn     *string   `json:"source_published_on"`
	RegistrationURL       string    `json:"registration_url"`
	PublishedAt           time.Time `json:"published_at"`
}

type PublicAdmissionEntry struct {
	ID                    string  `json:"id"`
	Title                 string  `json:"title"`
	ExpectedPublicationOn *string `json:"expected_publication_on"`
	RegistrationURL       string  `json:"registration_url"`
	SourceTitle           string  `json:"source_title"`
	SourcePublishedOn     *string `json:"source_published_on"`
	// 三级下钻新增：来源必须可核验，缺 URL 或核验日期的条目由服务层过滤。
	SourceURL  string  `json:"source_url"`
	SourceDate *string `json:"source_date"`
	VerifiedAt *string `json:"verified_at"`
	Status     string  `json:"status"`
}

// PublicCollege 是院校下的学院层级，带本年度开放状态与已过滤的招生条目。
type PublicCollege struct {
	ID      string                 `json:"id"`
	Name    string                 `json:"name"`
	Year    int                    `json:"year"`
	Entries []PublicAdmissionEntry `json:"entries"`
}

type PublicInstitution struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name"`
	Aliases          []string               `json:"aliases"`
	Region           string                 `json:"region"`
	Description      string                 `json:"description"`
	Colleges         []string               `json:"colleges"`
	CollegeCount     int                    `json:"college_count"`
	AdmissionEntries []PublicAdmissionEntry `json:"admission_entries"`
	// CollegeDirectory 供三级下钻接口使用，不进入院校列表响应。
	CollegeDirectory []PublicCollege `json:"-"`
}

type PublicInformationRepository interface {
	ListPublished(context.Context) ([]PublicInformation, error)
	GetPublished(context.Context, string) (PublicInformation, bool, error)
}

type PublicInstitutionRepository interface {
	ListPublicInstitutions(context.Context) ([]PublicInstitution, error)
	GetPublicInstitution(context.Context, string) (PublicInstitution, bool, error)
	ListPublicColleges(context.Context, string) ([]PublicCollege, bool, error)
	ListPublicEntries(context.Context, string, string) ([]PublicAdmissionEntry, bool, error)
}
