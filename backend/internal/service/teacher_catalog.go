package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrCatalogInvalid = errors.New("invalid catalog input")
var ErrCatalogConflict = repository.ErrCatalogConflict
var ErrCatalogNotFound = repository.ErrCatalogNotFound
var ErrCatalogKeyConflict = repository.ErrCatalogIdempotencyConflict

type TeacherCatalog struct {
	Store repository.TeacherCatalogStore
}

func validCatalogInput(in repository.CatalogInput) bool {
	length := func(s string) int { return utf8.RuneCountInString(s) }
	if !utf8.ValidString(in.Kind + in.Institution + in.College + in.Name + in.Summary + in.SourceType + in.SourceTitle + in.SourceURL + in.SourceDate) {
		return false
	}
	if in.Kind != "institution" && in.Kind != "program" && in.Kind != "mentor" {
		return false
	}
	if length(strings.TrimSpace(in.Institution)) < 1 || length(in.Institution) > 120 || length(in.College) > 120 || length(strings.TrimSpace(in.Name)) < 1 || length(in.Name) > 160 || length(strings.TrimSpace(in.Summary)) < 1 || length(in.Summary) > 2000 {
		return false
	}
	if in.SourceType != "official" && in.SourceType != "public_case" && in.SourceType != "organization_promotion" && in.SourceType != "internal_dataset" {
		return false
	}
	if length(strings.TrimSpace(in.SourceTitle)) < 1 || length(in.SourceTitle) > 200 || len(in.SourceURL) > 2048 {
		return false
	}
	if in.SourceType != "internal_dataset" || in.SourceURL != "" {
		u, err := url.Parse(in.SourceURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
			return false
		}
	}
	if in.SourceDate != "" {
		if _, err := time.Parse("2006-01-02", in.SourceDate); err != nil {
			return false
		}
	}
	return true
}

func (s TeacherCatalog) Create(ctx context.Context, actor, key string, in repository.CatalogInput) (repository.CatalogRecord, error) {
	if actor == "" || len(key) < 1 || len(key) > 128 || !validCatalogKey(key) || !validCatalogInput(in) {
		return repository.CatalogRecord{}, ErrCatalogInvalid
	}
	body, _ := json.Marshal(in)
	sum := sha256.Sum256(body)
	id, err := randomID()
	if err != nil {
		return repository.CatalogRecord{}, err
	}
	id = id[:8] + "-" + id[8:12] + "-" + id[12:16] + "-" + id[16:20] + "-" + id[20:]
	return s.Store.CreateCatalog(ctx, actor, key, hex.EncodeToString(sum[:]), id, in)
}
func (s TeacherCatalog) Update(ctx context.Context, actor, id string, version int, in repository.CatalogInput) (repository.CatalogRecord, error) {
	if actor == "" || !validUUID(id) || version < 1 || !validCatalogInput(in) {
		return repository.CatalogRecord{}, ErrCatalogInvalid
	}
	return s.Store.UpdateCatalog(ctx, actor, id, version, in)
}
func (s TeacherCatalog) Publish(ctx context.Context, actor, id string, version int, publish bool) (repository.CatalogRecord, error) {
	if actor == "" || !validUUID(id) || version < 1 {
		return repository.CatalogRecord{}, ErrCatalogInvalid
	}
	return s.Store.SetCatalogStatus(ctx, actor, id, version, publish)
}
func (s TeacherCatalog) TeacherList(ctx context.Context) ([]repository.CatalogRecord, error) {
	return s.Store.ListTeacherCatalog(ctx, 100)
}
func (s TeacherCatalog) PublicList(ctx context.Context) ([]repository.CatalogRecord, error) {
	return s.Store.ListPublishedCatalog(ctx, 200)
}

func validCatalogKey(key string) bool {
	for _, r := range key {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}
