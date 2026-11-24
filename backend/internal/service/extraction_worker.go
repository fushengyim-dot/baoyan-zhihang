package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"group-platform/internal/repository"
)

type ExtractionDisposition = repository.ExtractionDisposition

const (
	// Deferred leaves delivery unacknowledged; transport must back off, not spin.
	ExtractionDeferred    = repository.ExtractionDeferred
	ExtractionAcknowledge = repository.ExtractionAcknowledge
	ExtractionReject      = repository.ExtractionReject
)

var ErrExtractionWorkerUnavailable = errors.New("extraction worker unavailable")

type ExtractionWorker struct {
	Store     repository.ExtractionWorkerStore
	Originals repository.ExtractionOriginalReader
	Extractor TeacherDocumentExtractor
	Now       func() time.Time
}

type extractionMessage struct {
	Version int    `json:"version"`
	TaskID  string `json:"task_id"`
}

func canonicalExtractionID(id string) bool {
	if len(id) != 36 {
		return false
	}
	for i, c := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// Handle makes no broker acknowledgement itself. The transport must honor the
// returned disposition and treat ACK/NACK errors as channel failures.
func (w ExtractionWorker) Handle(ctx context.Context, body []byte) (ExtractionDisposition, error) {
	if len(body) == 0 || len(body) > 256 || !utf8.Valid(body) {
		return ExtractionReject, nil
	}
	var msg extractionMessage
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if dec.Decode(&msg) != nil || msg.Version != 1 || !canonicalExtractionID(msg.TaskID) {
		return ExtractionReject, nil
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		return ExtractionReject, nil
	}
	if ctx.Err() != nil || w.Store == nil || w.Originals == nil || w.Extractor == nil {
		return ExtractionDeferred, ErrExtractionWorkerUnavailable
	}
	lease, state, err := w.Store.Claim(ctx, msg.TaskID)
	if err != nil {
		return ExtractionDeferred, ErrExtractionWorkerUnavailable
	}
	if state == repository.ExtractionTerminal {
		return ExtractionAcknowledge, nil
	}
	if state != repository.ExtractionClaimed {
		return ExtractionDeferred, nil
	}
	now := time.Now
	if w.Now != nil {
		now = w.Now
	}
	validLease := func() bool { return ctx.Err() == nil && now().Before(lease.ExpiresAt) }
	if lease.Document.ID != msg.TaskID || lease.Token == "" || !validLease() {
		return ExtractionDeferred, ErrExtractionWorkerUnavailable
	}
	workLimit := min(30*time.Second, lease.ExpiresAt.Sub(now()))
	workCtx, cancel := context.WithTimeout(ctx, workLimit)
	defer cancel()
	fail := func(code string, retry bool) (ExtractionDisposition, error) {
		if !validLease() || workCtx.Err() != nil {
			return ExtractionDeferred, ErrExtractionWorkerUnavailable
		}
		if w.Store.Fail(workCtx, lease, code, retry) != nil {
			return ExtractionDeferred, ErrExtractionWorkerUnavailable
		}
		return ExtractionAcknowledge, nil
	}
	active, err := w.Store.ActiveTeacher(workCtx, lease.Document.TeacherID)
	if err != nil {
		return ExtractionDeferred, ErrExtractionWorkerUnavailable
	}
	if !active {
		return fail("authorization_revoked", false)
	}
	d := lease.Document
	if d.TeacherID == "" || d.SizeBytes < 1 || d.SizeBytes > 25<<20 || len(d.SHA256) != 64 {
		return fail("invalid_metadata", false)
	}
	if d.Format != "png" && d.Format != "pdf" && d.Format != "docx" {
		return fail("invalid_metadata", false)
	}
	data, err := w.Originals.Read(workCtx, d.ID, (25<<20)+1)
	if err != nil {
		return fail("original_unavailable", true)
	}
	hash := sha256.Sum256(data)
	if int64(len(data)) != d.SizeBytes || hex.EncodeToString(hash[:]) != d.SHA256 {
		return fail("original_integrity", false)
	}
	extracted, err := w.Extractor.ExtractDocument(workCtx, d.FileName, data)
	if err != nil {
		return fail("extraction_failed", !errors.Is(err, repository.ErrDocumentInvalid))
	}
	if extracted.Format != d.Format || extracted.PageCount < 1 || extracted.PageCount > 200 || len(extracted.Text) > 1<<20 || !utf8.ValidString(extracted.Text) || strings.TrimSpace(extracted.Text) == "" {
		return fail("invalid_extraction", false)
	}
	if !validLease() || workCtx.Err() != nil {
		return ExtractionDeferred, ErrExtractionWorkerUnavailable
	}
	if w.Store.Complete(workCtx, lease, extracted) != nil {
		return ExtractionDeferred, ErrExtractionWorkerUnavailable
	}
	return ExtractionAcknowledge, nil
}
