package service

import (
	"context"
	"group-platform/internal/repository"
	"testing"
)

type catalogStoreStub struct {
	lastActor, lastKey, lastHash string
	lastID                       string
	record                       repository.CatalogRecord
	list                         []repository.CatalogRecord
}

func (s *catalogStoreStub) CreateCatalog(_ context.Context, actor, key, hash, id string, in repository.CatalogInput) (repository.CatalogRecord, error) {
	s.lastActor, s.lastKey, s.lastHash, s.lastID = actor, key, hash, id
	s.record = repository.CatalogRecord{ID: id, Kind: in.Kind, Status: "draft", Version: 1}
	return s.record, nil
}
func (s *catalogStoreStub) ListTeacherCatalog(context.Context, int) ([]repository.CatalogRecord, error) {
	return s.list, nil
}
func (s *catalogStoreStub) UpdateCatalog(context.Context, string, string, int, repository.CatalogInput) (repository.CatalogRecord, error) {
	return repository.CatalogRecord{}, nil
}
func (s *catalogStoreStub) SetCatalogStatus(context.Context, string, string, int, bool) (repository.CatalogRecord, error) {
	return repository.CatalogRecord{}, nil
}
func (s *catalogStoreStub) ListPublishedCatalog(context.Context, int) ([]repository.CatalogRecord, error) {
	return s.list, nil
}

func validCatalogFixture() repository.CatalogInput {
	return repository.CatalogInput{Kind: "mentor", Institution: "示例大学", College: "计算学院", Name: "导师甲", Summary: "公开研究方向介绍", SourceType: "official", SourceTitle: "院系导师页", SourceURL: "https://example.edu/people/a", SourceDate: "2026-11-20"}
}
func TestTeacherCatalogValidatesProvenanceAndCreatesDraft(t *testing.T) {
	store := &catalogStoreStub{}
	catalog := TeacherCatalog{Store: store}
	record, err := catalog.Create(context.Background(), "teacher-1", "catalog_key_1", validCatalogFixture())
	if err != nil {
		t.Fatal(err)
	}
	if record.Status != "draft" || record.Version != 1 || len(record.ID) != 36 || store.lastActor != "teacher-1" || store.lastKey != "catalog_key_1" || store.lastHash == "" {
		t.Fatalf("record=%+v store=%+v", record, store)
	}
}
func TestTeacherCatalogInternalDatasetMayOmitPublicURL(t *testing.T) {
	store := &catalogStoreStub{}
	in := validCatalogFixture()
	in.SourceType = "internal_dataset"
	in.SourceURL = ""
	if _, err := (TeacherCatalog{Store: store}).Create(context.Background(), "teacher-1", "dataset_key", in); err != nil {
		t.Fatalf("internal source rejected without public URL: %v", err)
	}
}
func TestTeacherCatalogRejectsInvalidInputBeforeStore(t *testing.T) {
	for name, change := range map[string]func(*repository.CatalogInput){
		"http source":        func(v *repository.CatalogInput) { v.SourceURL = "http://example.edu/a" },
		"unknown provenance": func(v *repository.CatalogInput) { v.SourceType = "unverified" },
		"bad date":           func(v *repository.CatalogInput) { v.SourceDate = "2026-02-31" },
		"overlong summary":   func(v *repository.CatalogInput) { v.Summary = string(make([]byte, 2001)) },
	} {
		t.Run(name, func(t *testing.T) {
			store := &catalogStoreStub{}
			in := validCatalogFixture()
			change(&in)
			if _, err := (TeacherCatalog{Store: store}).Create(context.Background(), "teacher-1", "key", in); err != ErrCatalogInvalid {
				t.Fatalf("error=%v", err)
			}
			if store.lastID != "" {
				t.Fatal("invalid input reached store")
			}
		})
	}
}
func TestTeacherCatalogUpdateRequiresCanonicalIDAndVersion(t *testing.T) {
	store := &catalogStoreStub{}
	if _, err := (TeacherCatalog{Store: store}).Update(context.Background(), "teacher-1", "not-an-id", 1, validCatalogFixture()); err != ErrCatalogInvalid {
		t.Fatalf("error=%v", err)
	}
	if _, err := (TeacherCatalog{Store: store}).Update(context.Background(), "teacher-1", "00000000-0000-4000-8000-000000000001", 0, validCatalogFixture()); err != ErrCatalogInvalid {
		t.Fatalf("error=%v", err)
	}
}
