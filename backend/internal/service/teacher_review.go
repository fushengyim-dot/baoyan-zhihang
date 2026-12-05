package service

import (
	"context"
	"errors"
	"group-platform/internal/repository"
	"net/url"
	"strings"
	"unicode/utf8"
)

type originalIntegrity interface {
	Integrity(context.Context, string, string) error
}
type publicationIndexer interface {
	IndexDocument(context.Context, string) error
	WithdrawDocument(context.Context, string) error
}

type TeacherReviews struct {
	Store     repository.TeacherReviewStore
	Originals originalIntegrity
	Indexer   publicationIndexer
}

func (s TeacherReviews) Read(ctx context.Context, actor, id string) (repository.TeacherReview, error) {
	return s.Store.ReadReview(ctx, actor, id)
}
// Documents 列出该教师自己提交的资料；actor 为空时返回空列表，由 handler 拦成 401。
func (s TeacherReviews) Documents(ctx context.Context, actor string) ([]repository.DocumentSummary, error) {
	if strings.TrimSpace(actor) == "" {
		return nil, ErrUploadInvalid
	}
	return s.Store.Documents(ctx, actor)
}
func (s TeacherReviews) Correct(ctx context.Context, actor, id string, in repository.ReviewInput) (repository.TeacherReview, error) {
	u, e := url.Parse(in.OfficialURL)
	if in.ExpectedVersion < 0 || strings.TrimSpace(in.Text) == "" || len(in.Text) > 64<<10 || !utf8.ValidString(in.Text) || strings.TrimSpace(in.Institution) == "" || utf8.RuneCountInString(in.Institution) > 160 || len(in.OfficialURL) > 2048 || e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return repository.TeacherReview{}, ErrUploadInvalid
	}
	return s.Store.CorrectReview(ctx, actor, id, in)
}
func (s TeacherReviews) Publish(ctx context.Context, actor, id string, version int64, publish bool) (repository.TeacherReview, error) {
	if version < 1 {
		return repository.TeacherReview{}, ErrUploadInvalid
	}
	if publish {
		if s.Originals == nil {
			return repository.TeacherReview{}, errors.New("original check unavailable")
		}
		if err := s.Originals.Integrity(ctx, actor, id); err != nil {
			return repository.TeacherReview{}, err
		}
	}
	review, err := s.Store.SetPublication(ctx, actor, id, version, publish)
	if err != nil || s.Indexer == nil {
		return review, err
	}
	// Indexing is best effort: the reviewed text is already persisted and the
	// chunk rows keep a failed status, so keyword search still works.
	if publish {
		_ = s.Indexer.IndexDocument(ctx, review.ID)
	} else {
		_ = s.Indexer.WithdrawDocument(ctx, review.ID)
	}
	return review, nil
}
func (s TeacherReviews) Search(ctx context.Context, q string) ([]repository.PublishedChunk, error) {
	q = strings.TrimSpace(q)
	if !utf8.ValidString(q) || utf8.RuneCountInString(q) < 1 || utf8.RuneCountInString(q) > 100 {
		return nil, ErrUploadInvalid
	}
	return s.Store.SearchPublished(ctx, q)
}
