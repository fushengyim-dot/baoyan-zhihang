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
// DocumentSummary 是教师在“知识库”页看到的资料清单行：
// 不含正文，只给状态、来源、块数与字数，便于判断哪些已入库、哪些还等着审核。
type DocumentSummary struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	FileName    string `json:"file_name"`
	Format      string `json:"format"`
	Status      string `json:"status"`
	Version     int64  `json:"version"`
	Institution string `json:"institution"`
	OfficialURL string `json:"official_url"`
	Chunks      int    `json:"chunks"`
	Chars       int    `json:"chars"`
	SubmittedAt string `json:"submitted_at"`
}

type TeacherReviewStore interface {
	Documents(context.Context, string) ([]DocumentSummary, error)
	ReadReview(context.Context, string, string) (TeacherReview, error)
	CorrectReview(context.Context, string, string, ReviewInput) (TeacherReview, error)
	SetPublication(context.Context, string, string, int64, bool) (TeacherReview, error)
	SearchPublished(context.Context, string) ([]PublishedChunk, error)
}
