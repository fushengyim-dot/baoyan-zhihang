package repository

import (
	"context"
	"errors"
)

var ErrReviewConflict = errors.New("review conflict")

type TeacherReview struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Institution string `json:"institution"`
	OfficialURL string `json:"official_url"`
	Version     int64  `json:"version"`
	Status      string `json:"status"`
}
type ReviewInput struct {
	Text            string `json:"text"`
	Institution     string `json:"institution"`
	OfficialURL     string `json:"official_url"`
	ExpectedVersion int64  `json:"expected_version"`
}
type PublishedChunk struct {
	ID          string `json:"id"`
	Ordinal     int    `json:"ordinal"`
	Title       string `json:"title"`
	Text        string `json:"text"`
	Institution string `json:"institution"`
	OfficialURL string `json:"official_url"`
}
type TeacherReviewStore interface {
	ReadReview(context.Context, string, string) (TeacherReview, error)
	CorrectReview(context.Context, string, string, ReviewInput) (TeacherReview, error)
	SetPublication(context.Context, string, string, int64, bool) (TeacherReview, error)
	SearchPublished(context.Context, string) ([]PublishedChunk, error)
}
