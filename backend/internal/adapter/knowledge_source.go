package adapter

import (
	"context"
	"database/sql"
	"errors"
	"group-platform/internal/repository"
	"strings"
)

// PublishedKnowledgeSource reads only teacher-published revisions. A withdrawn
// document is not returned, so stale search results can never be rebuilt.
type PublishedKnowledgeSource struct{ DB *sql.DB }

func (s PublishedKnowledgeSource) PublishedDocument(ctx context.Context, documentID string) (repository.KnowledgeDocument, error) {
	var doc repository.KnowledgeDocument
	if strings.TrimSpace(documentID) == "" {
		return doc, repository.ErrNotFound
	}
	err := s.DB.QueryRowContext(ctx, `SELECT d.id, p.version, d.title, r.corrected_text
 FROM teacher_document_publication p
 JOIN teacher_source_documents d ON d.id = p.document_id
 JOIN teacher_document_reviews r ON r.document_id = p.document_id
 WHERE p.document_id = ? AND r.status = 'published'`, documentID).
		Scan(&doc.ID, &doc.Revision, &doc.Title, &doc.Text)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.KnowledgeDocument{}, repository.ErrNotFound
	}
	if err != nil {
		return repository.KnowledgeDocument{}, err
	}
	doc.Scope = repository.ScopePlatform
	return doc, nil
}
