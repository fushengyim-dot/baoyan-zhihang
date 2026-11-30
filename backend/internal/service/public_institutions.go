package service

import (
	"context"
	"log/slog"
	"strings"

	"group-platform/internal/repository"
)

type PublicInstitutionDirectory struct {
	Repository repository.PublicInstitutionRepository
}

func (s PublicInstitutionDirectory) List(ctx context.Context) ([]repository.PublicInstitution, error) {
	if s.Repository == nil {
		return nil, ErrPublicInstitutionUnavailable
	}
	items, err := s.Repository.ListPublicInstitutions(ctx)
	if err != nil {
		return nil, ErrPublicInstitutionUnavailable
	}
	for i := range items {
		switch {
		case len(items[i].CollegeDirectory) > 0:
			items[i].CollegeCount = len(items[i].CollegeDirectory)
		default:
			items[i].CollegeCount = len(items[i].Colleges)
		}
	}
	return items, nil
}

func (s PublicInstitutionDirectory) Get(ctx context.Context, id string) (repository.PublicInstitution, error) {
	if !validUUID(id) {
		return repository.PublicInstitution{}, ErrPublicInstitutionNotFound
	}
	if s.Repository == nil {
		return repository.PublicInstitution{}, ErrPublicInstitutionUnavailable
	}
	item, found, err := s.Repository.GetPublicInstitution(ctx, id)
	if err != nil {
		return repository.PublicInstitution{}, ErrPublicInstitutionUnavailable
	}
	if !found {
		return repository.PublicInstitution{}, ErrPublicInstitutionNotFound
	}
	return item, nil
}

// Colleges 返回院校下的本年度开放学院，条目已在服务层过滤：只保留来源可核验的。
func (s PublicInstitutionDirectory) Colleges(ctx context.Context, institutionID string) ([]repository.PublicCollege, error) {
	if !validUUID(institutionID) {
		return nil, ErrPublicInstitutionNotFound
	}
	if s.Repository == nil {
		return nil, ErrPublicInstitutionUnavailable
	}
	colleges, found, err := s.Repository.ListPublicColleges(ctx, institutionID)
	if err != nil {
		return nil, ErrPublicInstitutionUnavailable
	}
	if !found {
		return nil, ErrPublicInstitutionNotFound
	}
	out := make([]repository.PublicCollege, 0, len(colleges))
	for _, college := range colleges {
		college.Entries = verifiableEntries(college.Entries)
		out = append(out, college)
	}
	return out, nil
}

// Entries 返回某学院下的招生信息，同样在服务层过滤；学院不属于该院校时按未找到处理。
func (s PublicInstitutionDirectory) Entries(ctx context.Context, institutionID, collegeID string) ([]repository.PublicAdmissionEntry, error) {
	if !validUUID(institutionID) || !validUUID(collegeID) {
		return nil, ErrPublicInstitutionNotFound
	}
	if s.Repository == nil {
		return nil, ErrPublicInstitutionUnavailable
	}
	entries, found, err := s.Repository.ListPublicEntries(ctx, institutionID, collegeID)
	if err != nil {
		return nil, ErrPublicInstitutionUnavailable
	}
	if !found {
		return nil, ErrPublicInstitutionNotFound
	}
	return verifiableEntries(entries), nil
}

// verifiableEntries 是"无来源不入学生端"的唯一判定点：缺核验日期或来源不是 https 的一律丢弃。
// 前端不再承担过滤，避免两条口径。
func verifiableEntries(entries []repository.PublicAdmissionEntry) []repository.PublicAdmissionEntry {
	out := make([]repository.PublicAdmissionEntry, 0, len(entries))
	for _, entry := range entries {
		if reason := entryRejectionReason(entry); reason != "" {
			slog.Warn("public admission entry rejected", "entry_id", entry.ID, "reason", reason)
			continue
		}
		out = append(out, entry)
	}
	return out
}

// entryRejectionReason 返回拒绝原因；空字符串表示通过。拒绝原因会进日志，便于教师端补录。
func entryRejectionReason(entry repository.PublicAdmissionEntry) string {
	if entry.VerifiedAt == nil || *entry.VerifiedAt == "" {
		return "missing_verified_at"
	}
	if !strings.HasPrefix(entry.SourceURL, "https://") {
		return "non_https_source"
	}
	return ""
}
