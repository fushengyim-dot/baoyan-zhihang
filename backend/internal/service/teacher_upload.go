package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"group-platform/internal/repository"
)

var ErrUploadInvalid = repository.ErrDocumentInvalid
var ErrUploadConflict = repository.ErrTeacherUploadConflict
var ErrUploadNotFound = repository.ErrTeacherUploadNotFound

type TeacherOCR interface {
	ExtractPNG(context.Context, []byte) (string, error)
}
type TeacherDocumentExtractor interface {
	ExtractDocument(context.Context, string, []byte) (repository.ExtractedDocument, error)
}
type TeacherUploadStore interface {
	Find(context.Context, string, string) (repository.TeacherOriginalReference, bool, error)
	Save(context.Context, repository.TeacherOriginalReference) error
	Integrity(context.Context, string, string) error
}
type TeacherUpload struct {
	Files     OriginalStager
	Store     TeacherUploadStore
	OCR       TeacherOCR
	Documents TeacherDocumentExtractor
}
type TeacherUploadInput struct {
	TeacherID, Key, Title, FileName string
	Data                            []byte
}
type TeacherUploadResult struct {
	ID     string `json:"id"`
	Status string `json:"review_status"`
}

func (s TeacherUpload) Submit(ctx context.Context, in TeacherUploadInput) (TeacherUploadResult, error) {
	fail := TeacherUploadResult{}
	format, err := validateTeacherUpload(in)
	if err != nil {
		return fail, err
	}
	if s.Files == nil || s.Store == nil || (s.Documents == nil && (s.OCR == nil || format != "png")) {
		return fail, errors.New("upload unavailable")
	}
	sum := sha256.Sum256(in.Data)
	hash := hex.EncodeToString(sum[:])
	metadata, _ := json.Marshal([]string{in.Title, in.FileName, hash})
	requestSum := sha256.Sum256(metadata)
	requestHash := hex.EncodeToString(requestSum[:])
	replay := func(d repository.TeacherOriginalReference) (TeacherUploadResult, error) {
		if d.RequestHash != requestHash {
			return fail, ErrUploadConflict
		}
		if err := s.Store.Integrity(ctx, in.TeacherID, d.ID); err != nil {
			return fail, err
		}
		status := d.ReviewStatus
		if status == "" {
			status = "pending"
		}
		return TeacherUploadResult{d.ID, status}, nil
	}
	previous, found, err := s.Store.Find(ctx, in.TeacherID, in.Key)
	if err != nil {
		return fail, err
	}
	if found {
		return replay(previous)
	}
	var extracted repository.ExtractedDocument
	if s.Documents != nil {
		extracted, err = s.Documents.ExtractDocument(ctx, in.FileName, in.Data)
	} else {
		extracted.Format = "png"
		extracted.PageCount = 1
		extracted.Text, err = s.OCR.ExtractPNG(ctx, in.Data)
	}
	text := extracted.Text
	if err != nil {
		return fail, err
	}
	if strings.TrimSpace(text) == "" || len(text) > 1<<20 || !utf8.ValidString(text) {
		return fail, errors.New("extraction unavailable")
	}
	var raw [16]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return fail, err
	}
	raw[6] = (raw[6] & 15) | 64
	raw[8] = (raw[8] & 63) | 128
	id := fmt.Sprintf("%x-%x-%x-%x-%x", raw[:4], raw[4:6], raw[6:8], raw[8:10], raw[10:])
	if extracted.Format != format {
		return fail, errors.New("extraction format mismatch")
	}
	passages, _ := json.Marshal(extracted.Segments)
	if extracted.Segments == nil {
		passages = []byte("[]")
	}
	doc := repository.TeacherOriginalReference{ID: id, Title: in.Title, FileName: in.FileName, Format: format, SHA256: hash, SizeBytes: int64(len(in.Data)), TeacherID: in.TeacherID, IdempotencyKey: in.Key, RequestHash: requestHash, ExtractedText: text, PassagesJSON: string(passages), PageCount: extracted.PageCount, SubmittedAt: time.Now().UTC()}
	if err = s.Files.Stage(ctx, id, in.Data); err != nil {
		return fail, err
	}
	if err = s.Store.Save(ctx, doc); err != nil {
		// A concurrent identical request may have won. Neither original is deleted.
		existing, ok, lookupErr := s.Store.Find(ctx, in.TeacherID, in.Key)
		if lookupErr == nil && ok {
			return replay(existing)
		}
		return fail, err
	}
	return TeacherUploadResult{id, "pending"}, nil
}

func (s TeacherUpload) Integrity(ctx context.Context, actor, id string) error {
	if actor == "" || len(id) != 36 {
		return ErrUploadNotFound
	}
	if s.Store == nil {
		return errors.New("upload unavailable")
	}
	return s.Store.Integrity(ctx, actor, id)
}
