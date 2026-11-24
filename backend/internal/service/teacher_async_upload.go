package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"time"
)

type TeacherAsyncUpload struct {
	Files     OriginalStager
	Originals repository.ExtractionOriginalReader
	Store     repository.ExtractionSubmissionStore
}
type ExtractionTaskResult struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	Attempts    int    `json:"attempts"`
	FailureCode string `json:"failure_code,omitempty"`
	DocumentID  string `json:"document_id,omitempty"`
}

func taskResult(t repository.ExtractionTask) (ExtractionTaskResult, error) {
	result := ExtractionTaskResult{ID: t.Document.ID, Status: t.State, Attempts: t.Attempts}
	if !canonicalExtractionID(result.ID) || result.Attempts < 0 || result.Attempts > 5 {
		return ExtractionTaskResult{}, ErrExtractionWorkerUnavailable
	}
	switch t.State {
	case "pending", "processing":
	case "succeeded":
		result.DocumentID = t.Document.ID
	case "failed":
		switch t.FailureCode {
		case "authorization_revoked", "invalid_metadata", "original_unavailable", "original_integrity", "extraction_failed", "invalid_extraction", "attempts_exhausted":
			result.FailureCode = t.FailureCode
		default:
			result.FailureCode = "extraction_failed"
		}
	default:
		return ExtractionTaskResult{}, ErrExtractionWorkerUnavailable
	}
	return result, nil
}
func (s TeacherAsyncUpload) authorized(ctx context.Context, actor string) error {
	if s.Store == nil {
		return ErrExtractionWorkerUnavailable
	}
	if actor == "" {
		return repository.ErrExtractionForbidden
	}
	active, err := s.Store.ActiveTeacher(ctx, actor)
	if err != nil {
		return ErrExtractionWorkerUnavailable
	}
	if !active {
		return repository.ErrExtractionForbidden
	}
	return nil
}
func (s TeacherAsyncUpload) Status(ctx context.Context, actor, id string) (ExtractionTaskResult, error) {
	if err := s.authorized(ctx, actor); err != nil {
		return ExtractionTaskResult{}, err
	}
	if !canonicalExtractionID(id) {
		return ExtractionTaskResult{}, ErrUploadNotFound
	}
	task, err := s.Store.Task(ctx, actor, id)
	if err != nil {
		return ExtractionTaskResult{}, err
	}
	if task.Document.TeacherID != actor || task.Document.ID != id {
		return ExtractionTaskResult{}, ErrUploadNotFound
	}
	return taskResult(task)
}
func (s TeacherAsyncUpload) Submit(ctx context.Context, in TeacherUploadInput) (ExtractionTaskResult, error) {
	empty := ExtractionTaskResult{}
	if err := s.authorized(ctx, in.TeacherID); err != nil {
		return empty, err
	}
	format, err := validateTeacherUpload(in)
	if err != nil {
		return empty, err
	}
	if format == "pdf" && !bytes.HasPrefix(in.Data, []byte("%PDF-")) {
		return empty, ErrUploadInvalid
	}
	if format == "docx" && !bytes.HasPrefix(in.Data, []byte{'P', 'K', 3, 4}) {
		return empty, ErrUploadInvalid
	}
	if s.Files == nil || s.Originals == nil {
		return empty, ErrExtractionWorkerUnavailable
	}
	hash := sha256.Sum256(in.Data)
	digest := hex.EncodeToString(hash[:])
	meta, _ := json.Marshal([]string{in.Title, in.FileName, digest})
	requestHash := sha256.Sum256(meta)
	requestDigest := hex.EncodeToString(requestHash[:])
	replay := func(t repository.ExtractionTask) (ExtractionTaskResult, error) {
		d := t.Document
		if d.TeacherID != in.TeacherID || d.IdempotencyKey != in.Key {
			return empty, ErrExtractionWorkerUnavailable
		}
		if d.RequestHash != requestDigest {
			return empty, ErrUploadConflict
		}
		if d.SHA256 != digest || d.SizeBytes != int64(len(in.Data)) {
			return empty, ErrExtractionWorkerUnavailable
		}
		data, e := s.Originals.Read(ctx, d.ID, (25<<20)+1)
		if e != nil {
			return empty, ErrExtractionWorkerUnavailable
		}
		sum := sha256.Sum256(data)
		if int64(len(data)) != d.SizeBytes || hex.EncodeToString(sum[:]) != d.SHA256 {
			return empty, ErrExtractionWorkerUnavailable
		}
		return taskResult(t)
	}
	previous, found, err := s.Store.FindTask(ctx, in.TeacherID, in.Key)
	if err != nil {
		return empty, err
	}
	if found {
		return replay(previous)
	}
	var raw [16]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return empty, ErrExtractionWorkerUnavailable
	}
	raw[6] = (raw[6] & 15) | 64
	raw[8] = (raw[8] & 63) | 128
	id := fmt.Sprintf("%x-%x-%x-%x-%x", raw[:4], raw[4:6], raw[6:8], raw[8:10], raw[10:])
	d := repository.TeacherOriginalReference{ID: id, TeacherID: in.TeacherID, Title: in.Title, FileName: in.FileName, Format: format, SizeBytes: int64(len(in.Data)), SHA256: digest, RequestHash: requestDigest, IdempotencyKey: in.Key, SubmittedAt: time.Now().UTC()}
	if err = s.Files.Stage(ctx, id, in.Data); err != nil {
		return empty, ErrExtractionWorkerUnavailable
	}
	saved, e := s.Originals.Read(ctx, id, (25<<20)+1)
	if e != nil {
		return empty, ErrExtractionWorkerUnavailable
	}
	savedHash := sha256.Sum256(saved)
	if len(saved) != len(in.Data) || hex.EncodeToString(savedHash[:]) != digest {
		return empty, ErrExtractionWorkerUnavailable
	}
	stored, err := s.Store.Enqueue(ctx, d)
	if err != nil {
		// Retain both certain and uncertain originals; resolve only verified committed replay.
		if errors.Is(err, repository.ErrExtractionForbidden) {
			return empty, err
		}
		existing, ok, lookupErr := s.Store.FindTask(ctx, in.TeacherID, in.Key)
		if lookupErr == nil && ok {
			return replay(existing)
		}
		return empty, err
	}
	task, err := s.Store.Task(ctx, in.TeacherID, stored)
	if err != nil {
		return empty, err
	}
	return replay(task)
}
