package adapter

import (
	"context"
	"strings"
	"time"

	"group-platform/internal/repository"
)

// SyntheticPublicInformation 是本地演示用的只读种子。公开目录只放来源可核验的真实院校；
// 缺核验日期或非 https 的条目仅保留在三级目录里，由服务层过滤，不进学生端公开视图。
type SyntheticPublicInformation struct {
	Items        []repository.PublicInformation
	Institutions []repository.PublicInstitution
}

func NewSyntheticPublicInformation() SyntheticPublicInformation {
	date := func(value string) *string { return &value }
	entry := func(id, title, url, verifiedAt, status string) repository.PublicAdmissionEntry {
		return repository.PublicAdmissionEntry{ID: id, Title: title, SourceTitle: title, SourceURL: url, VerifiedAt: date(verifiedAt), Status: status, RegistrationURL: url}
	}
	institutions := []repository.PublicInstitution{
		{ID: "20000000-0000-4000-8000-000000000004", Name: "北京大学", Aliases: []string{"北大", "PKU"}, Region: "华北 · 北京", Description: "真实院校：来源与核验日期取自 official_sources.csv。", Colleges: []string{"计算机学院", "国际法学院", "燕京学堂"}, CollegeDirectory: []repository.PublicCollege{
			{ID: "40000000-0000-4000-8000-000000000001", Name: "计算机学院", Year: 2027, Entries: []repository.PublicAdmissionEntry{
				entry("30000000-0000-4000-8000-000000000011", "研究生招生栏目（2026 年度）", "https://cs.pku.edu.cn/zsxx/yjszs.htm", "2026-11-14", "closed"),
			}},
			{ID: "40000000-0000-4000-8000-000000000002", Name: "国际法学院", Year: 2027, Entries: []repository.PublicAdmissionEntry{
				entry("30000000-0000-4000-8000-000000000012", "招生动态栏目（2026 年度）", "https://stl.pku.edu.cn/cn/news/admissions/admissionsnews/page2.html", "2026-11-14", "closed"),
				{ID: "30000000-0000-4000-8000-000000000013", Title: "招生动态（待补核验）", SourceURL: "https://stl.pku.edu.cn/cn/news/admissions/a4195.html", Status: "closed"},
			}},
			{ID: "40000000-0000-4000-8000-000000000003", Name: "燕京学堂", Year: 2027, Entries: []repository.PublicAdmissionEntry{
				entry("30000000-0000-4000-8000-000000000014", "研究生院夏令营目录（2026 年度）", "https://admission.pku.edu.cn/xly/index1.htm", "2026-11-15", "closed"),
				{ID: "30000000-0000-4000-8000-000000000015", Title: "夏令营目录（来源不合规）", SourceURL: "http://yenching.pku.edu.cn/info/1040/5974.htm", VerifiedAt: date("2026-11-15"), Status: "closed"},
			}},
		}},
		{ID: "20000000-0000-4000-8000-000000000005", Name: "上海交通大学", Aliases: []string{"上交", "SJTU"}, Region: "华东 · 上海", Description: "真实院校：来源与核验日期取自 official_sources.csv。", Colleges: []string{"计算机学院", "人工智能学院"}, CollegeDirectory: []repository.PublicCollege{
			{ID: "40000000-0000-4000-8000-000000000004", Name: "计算机学院", Year: 2027, Entries: []repository.PublicAdmissionEntry{
				entry("30000000-0000-4000-8000-000000000016", "研究生培养招生工作栏目（2026 年度）", "https://www.cs.sjtu.edu.cn/bsyjs_zsgz.html", "2026-11-14", "closed"),
			}},
			{ID: "40000000-0000-4000-8000-000000000005", Name: "人工智能学院", Year: 2027, Entries: []repository.PublicAdmissionEntry{
				entry("30000000-0000-4000-8000-000000000017", "招生通知栏目（2026 年度）", "https://sai.sjtu.edu.cn/cn/list/qs", "2026-11-14", "closed"),
			}},
		}},
		{ID: "20000000-0000-4000-8000-000000000006", Name: "北京交通大学", Aliases: []string{"北交", "BJTU"}, Region: "华北 · 北京", Description: "真实院校：来源与核验日期取自 official_sources.csv。", Colleges: []string{"计算机科学与技术学院"}, CollegeDirectory: []repository.PublicCollege{
			{ID: "40000000-0000-4000-8000-000000000006", Name: "计算机科学与技术学院", Year: 2027, Entries: []repository.PublicAdmissionEntry{
				entry("30000000-0000-4000-8000-000000000018", "研究生招生通知公告栏目（2026 年度）", "https://cs.bjtu.edu.cn/zsjy/yjszs3/yjszs_tzgg/index.htm", "2026-11-14", "closed"),
			}},
		}},
	}

	// Items 与三级目录同源：只派生通过 https 与核验日期校验的条目，供直接检索与日历视图使用。
	items := make([]repository.PublicInformation, 0)
	for _, inst := range institutions {
		for _, college := range inst.CollegeDirectory {
			for _, e := range college.Entries {
				if e.VerifiedAt == nil || *e.VerifiedAt == "" || !strings.HasPrefix(e.SourceURL, "https://") {
					continue
				}
				published, _ := time.ParseInLocation("2006-01-02", *e.VerifiedAt, time.UTC)
				items = append(items, repository.PublicInformation{
					ID:                    e.ID,
					InstitutionName:       inst.Name,
					InstitutionAliases:    inst.Aliases,
					CollegeNames:          []string{college.Name},
					Title:                 e.Title,
					Body:                  "来源栏目：" + e.SourceTitle,
					ExpectedPublicationOn: e.VerifiedAt,
					SourceTitle:           e.SourceTitle,
					SourcePublishedOn:     e.VerifiedAt,
					RegistrationURL:       e.SourceURL,
					PublishedAt:          published,
				})
			}
		}
	}
	return SyntheticPublicInformation{Items: items, Institutions: institutions}
}

func (r SyntheticPublicInformation) ListPublished(ctx context.Context) ([]repository.PublicInformation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]repository.PublicInformation(nil), r.Items...), nil
}

func (r SyntheticPublicInformation) GetPublished(ctx context.Context, id string) (repository.PublicInformation, bool, error) {
	if err := ctx.Err(); err != nil {
		return repository.PublicInformation{}, false, err
	}
	for _, item := range r.Items {
		if item.ID == id {
			return item, true, nil
		}
	}
	return repository.PublicInformation{}, false, nil
}

func (r SyntheticPublicInformation) ListPublicInstitutions(ctx context.Context) ([]repository.PublicInstitution, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]repository.PublicInstitution(nil), r.Institutions...), nil
}

func (r SyntheticPublicInformation) GetPublicInstitution(ctx context.Context, id string) (repository.PublicInstitution, bool, error) {
	if err := ctx.Err(); err != nil {
		return repository.PublicInstitution{}, false, err
	}
	for _, institution := range r.Institutions {
		if institution.ID == id {
			return institution, true, nil
		}
	}
	return repository.PublicInstitution{}, false, nil
}

func (r SyntheticPublicInformation) ListPublicColleges(ctx context.Context, institutionID string) ([]repository.PublicCollege, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	for _, institution := range r.Institutions {
		if institution.ID == institutionID {
			return append([]repository.PublicCollege(nil), institution.CollegeDirectory...), true, nil
		}
	}
	return nil, false, nil
}

func (r SyntheticPublicInformation) ListPublicEntries(ctx context.Context, institutionID, collegeID string) ([]repository.PublicAdmissionEntry, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	for _, institution := range r.Institutions {
		if institution.ID != institutionID {
			continue
		}
		for _, college := range institution.CollegeDirectory {
			if college.ID == collegeID {
				return append([]repository.PublicAdmissionEntry(nil), college.Entries...), true, nil
			}
		}
		return nil, false, nil
	}
	return nil, false, nil
}
