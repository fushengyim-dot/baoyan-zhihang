package handler

import (
	"bytes"
	"context"
	"group-platform/internal/adapter"
	"group-platform/internal/service"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// B 批（院校库三级下钻）的红灯用例：先写期望，不先写实现。
// 期望：院校 → 本年度开放学院 → 学院招生信息，且每条招生信息带来源与核验日期。
func TestInstitutionCollegeDrilldown(t *testing.T) {
	fixture := adapter.NewSyntheticPublicInformation()
	institution := fixture.Institutions[3] // 北京大学（真实院校种子）
	h := NewWithPublicData(
		service.Service{Version: "test-v1", MySQL: probe(func(c context.Context) error { return nil }), Qdrant: probe(func(c context.Context) error { return nil }), Now: time.Now},
		service.PublicInformation{Repository: fixture},
		service.PublicInstitutionDirectory{Repository: fixture},
		slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)),
	)

	colleges := request(h, "GET", "/api/v1/public-institutions/"+institution.ID+"/colleges")
	if colleges.Code != 200 {
		t.Fatalf("college list: %d %s", colleges.Code, colleges.Body.String())
	}
	body := colleges.Body.String()
	for _, field := range []string{`"name"`, `"year"`, `"entries"`} {
		if !strings.Contains(body, field) {
			t.Errorf("college list missing field %s: %s", field, body)
		}
	}

	entries := request(h, "GET", "/api/v1/public-institutions/"+institution.ID+"/colleges/"+"40000000-0000-4000-8000-000000000001"+"/entries")
	if entries.Code != 200 {
		t.Fatalf("entry list: %d %s", entries.Code, entries.Body.String())
	}
	entryBody := entries.Body.String()
	for _, field := range []string{`"title"`, `"source_url"`, `"source_date"`, `"verified_at"`, `"status"`} {
		if !strings.Contains(entryBody, field) {
			t.Errorf("entry list missing field %s: %s", field, entryBody)
		}
	}

	// 无来源不入学生端：缺核验日期与非 https 的条目必须在服务端被丢弃。
	missingVerified := request(h, "GET", "/api/v1/public-institutions/"+institution.ID+"/colleges/40000000-0000-4000-8000-000000000002/entries")
	if strings.Contains(missingVerified.Body.String(), "待补核验") {
		t.Errorf("entry without verified_at leaked to students: %s", missingVerified.Body.String())
	}
	insecureSource := request(h, "GET", "/api/v1/public-institutions/"+institution.ID+"/colleges/40000000-0000-4000-8000-000000000003/entries")
	if strings.Contains(insecureSource.Body.String(), "来源不合规") {
		t.Errorf("non-https source leaked to students: %s", insecureSource.Body.String())
	}
	if w := request(h, "GET", "/api/v1/public-institutions/"+institution.ID+"/colleges/20000000-0000-4000-8000-000000000099/entries"); w.Code != 404 {
		t.Errorf("unknown college: %d", w.Code)
	}
}
