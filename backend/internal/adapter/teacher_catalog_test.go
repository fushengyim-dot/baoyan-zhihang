package adapter

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestListPublishedCatalogExcludesInternalDatasetRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	query := `SELECT ` + catalogColumns + ` FROM teacher_catalog_records WHERE status='published' AND source_type<>'internal_dataset' ORDER BY kind,institution,name,id LIMIT ?`
	updated := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	mock.ExpectQuery(regexp.QuoteMeta(query)).WithArgs(200).WillReturnRows(sqlmock.NewRows([]string{"id", "kind", "institution", "college", "name", "summary", "source_type", "source_title", "source_url", "source_date", "status", "version_no", "updated_at"}).AddRow("catalog-id", "program", "示例大学", "计算学院", "计算机", "公开说明", "public_case", "公开案例", "https://example.org/case", nil, "published", 2, updated))
	items, err := (TeacherCatalogStore{DB: db}).ListPublishedCatalog(context.Background(), 200)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].SourceType != "public_case" || items[0].Status != "published" {
		t.Fatalf("items=%+v", items)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestSearchPublishedCatalogUsesBoundedQueryAndExcludesInternalRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	query := `SELECT ` + catalogColumns + ` FROM teacher_catalog_records WHERE status='published' AND source_type<>'internal_dataset' AND (?='' OR kind=?) AND LOCATE(LOWER(?),LOWER(CONCAT_WS(' ',institution,college,name,summary)))>0 ORDER BY kind,institution,name,id LIMIT ?`
	updated := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	columns := []string{"id", "kind", "institution", "college", "name", "summary", "source_type", "source_title", "source_url", "source_date", "status", "version_no", "updated_at"}
	mock.ExpectQuery(regexp.QuoteMeta(query)).WithArgs("mentor", "mentor", "计算机", 20).WillReturnRows(
		sqlmock.NewRows(columns).AddRow("mentor-1", "mentor", "示例大学", "计算学院", "张老师", "计算机方向", "official", "导师主页", "https://example.org/mentor", nil, "published", 3, updated),
	)
	items, err := (TeacherCatalogStore{DB: db}).SearchPublishedCatalog(context.Background(), "计算机", "mentor", 20)
	if err != nil || len(items) != 1 || items[0].ID != "mentor-1" || items[0].SourceType != "official" {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestSearchPublishedCatalogRejectsInvalidBoundsBeforeQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := TeacherCatalogStore{DB: db}
	for _, tc := range []struct {
		query string
		kind  string
		limit int
	}{{"", "", 20}, {"计算机", "arbitrary", 20}, {"计算机", "", 21}} {
		if _, err := store.SearchPublishedCatalog(context.Background(), tc.query, tc.kind, tc.limit); err == nil {
			t.Fatalf("invalid query accepted: %+v", tc)
		}
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
