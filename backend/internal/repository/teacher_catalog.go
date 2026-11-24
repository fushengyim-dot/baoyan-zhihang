package repository

import (
	"context"
	"errors"
)

var ErrCatalogConflict = errors.New("catalog version conflict")
var ErrCatalogNotFound = errors.New("catalog record not found")
var ErrCatalogIdempotencyConflict = errors.New("catalog idempotency conflict")

type CatalogRecord struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Institution string `json:"institution"`
	College     string `json:"college"`
	Name        string `json:"name"`
	Summary     string `json:"summary"`
	SourceType  string `json:"source_type"`
	SourceTitle string `json:"source_title"`
	SourceURL   string `json:"source_url"`
	SourceDate  string `json:"source_date,omitempty"`
	Status      string `json:"status"`
	Version     int    `json:"version"`
	UpdatedAt   string `json:"updated_at"`
}

type CatalogInput struct {
	Kind        string `json:"kind"`
	Institution string `json:"institution"`
	College     string `json:"college"`
	Name        string `json:"name"`
	Summary     string `json:"summary"`
	SourceType  string `json:"source_type"`
	SourceTitle string `json:"source_title"`
	SourceURL   string `json:"source_url"`
	SourceDate  string `json:"source_date,omitempty"`
}

type TeacherCatalogStore interface {
	CreateCatalog(context.Context, string, string, string, string, CatalogInput) (CatalogRecord, error)
	ListTeacherCatalog(context.Context, int) ([]CatalogRecord, error)
	UpdateCatalog(context.Context, string, string, int, CatalogInput) (CatalogRecord, error)
	SetCatalogStatus(context.Context, string, string, int, bool) (CatalogRecord, error)
	ListPublishedCatalog(context.Context, int) ([]CatalogRecord, error)
}

// PositioningCatalogSearch is the read-only projection available to a
// positioning run. It must return only published, non-internal records.
type PositioningCatalogSearch interface {
	SearchPublishedCatalog(context.Context, string, string, int) ([]CatalogRecord, error)
}
