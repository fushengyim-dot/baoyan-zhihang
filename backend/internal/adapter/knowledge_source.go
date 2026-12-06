package adapter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
	var classCode, audience sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT d.id, p.version, d.title, r.corrected_text, a.class_code, d.audience
 FROM teacher_document_publication p
 JOIN teacher_source_documents d ON d.id = p.document_id
 JOIN teacher_document_reviews r ON r.document_id = p.document_id
 LEFT JOIN synthetic_accounts a ON a.id = d.submitted_by
 WHERE p.document_id = ? AND r.status = 'published'`, documentID).
		Scan(&doc.ID, &doc.Revision, &doc.Title, &doc.Text, &classCode, &audience)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.KnowledgeDocument{}, repository.ErrNotFound
	}
	if err != nil {
		return repository.KnowledgeDocument{}, err
	}
	doc.Scope = repository.ScopeTeacher
	if audience.String == "public" {
		doc.Scope = repository.ScopePlatform
	}
	if strings.TrimSpace(classCode.String) != "" {
		doc.Scope = repository.ScopeClassPrefix + strings.TrimSpace(classCode.String)
	}
	return doc, nil
}

// ListPublishedDocuments returns every currently published document id so the
// chunk and vector index can be rebuilt from authoritative source text.
func ListPublishedDocuments(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT p.document_id FROM teacher_document_publication p
 JOIN teacher_document_reviews r ON r.document_id = p.document_id AND r.status = 'published'
 ORDER BY p.document_id`)
	if err != nil {
		return nil, fmt.Errorf("published document listing failed: %w", err)
	}
	defer rows.Close()
	ids := make([]string, 0, 64)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("published document listing failed: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
