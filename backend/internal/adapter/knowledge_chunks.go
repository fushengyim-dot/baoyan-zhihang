package adapter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"strings"
)

// KnowledgeChunkStore keeps chunk text and offsets in MySQL. Chunk text is
// never duplicated into logs or the vector database.
type KnowledgeChunkStore struct{ DB *sql.DB }

func (s KnowledgeChunkStore) ReplaceDocumentChunks(ctx context.Context, doc repository.KnowledgeDocument, chunks []repository.KnowledgeChunk) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("knowledge transaction failed: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM knowledge_chunks WHERE document_id = ?`, doc.ID); err != nil {
		return fmt.Errorf("knowledge cleanup failed: %w", err)
	}
	for _, chunk := range chunks {
		if _, err := tx.ExecContext(ctx, `INSERT INTO knowledge_chunks
(chunk_id, document_id, revision, owner_scope, document_title, sequence, heading_path, body, start_char, end_char, index_status, embedding_model)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			chunk.ChunkID, doc.ID, doc.Revision, doc.Scope, truncateRunes(doc.Title, 200), chunk.Sequence,
			truncateRunes(chunk.HeadingPath, 512), chunk.Text, chunk.StartChar, chunk.EndChar,
			chunk.IndexStatus, chunk.EmbeddingMode); err != nil {
			return fmt.Errorf("knowledge insert failed: %w", err)
		}
	}
	return tx.Commit()
}

func (s KnowledgeChunkStore) MarkChunkStatus(ctx context.Context, chunkID, status, model string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE knowledge_chunks SET index_status = ?, embedding_model = ? WHERE chunk_id = ?`, status, model, chunkID)
	if err != nil {
		return fmt.Errorf("knowledge status update failed: %w", err)
	}
	return nil
}

func (s KnowledgeChunkStore) DeactivateDocument(ctx context.Context, documentID string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE knowledge_chunks SET active = 0 WHERE document_id = ?`, documentID)
	if err != nil {
		return fmt.Errorf("knowledge withdrawal failed: %w", err)
	}
	return nil
}

func (s KnowledgeChunkStore) KeywordSearch(ctx context.Context, scopes []string, query string, limit int) ([]repository.KnowledgeHit, error) {
	if len(scopes) == 0 || limit < 1 {
		return nil, nil
	}
	placeholders := make([]string, len(scopes))
	// Argument order follows the statement: the score expression first, then the
	// scope list, then the filtering expression, then the limit.
	args := make([]any, 0, len(scopes)+3)
	args = append(args, query)
	for i, scope := range scopes {
		placeholders[i] = "?"
		args = append(args, scope)
	}
	args = append(args, query, limit)
	rows, err := s.DB.QueryContext(ctx, `SELECT chunk_id, document_id, revision, sequence, document_title, heading_path, body, start_char, end_char, index_status, embedding_model,
 MATCH(body) AGAINST (? IN NATURAL LANGUAGE MODE) AS score
 FROM knowledge_chunks
 WHERE active = 1 AND index_status = 'ready' AND owner_scope IN (`+strings.Join(placeholders, ",")+`)
 AND MATCH(body) AGAINST (? IN NATURAL LANGUAGE MODE)
 ORDER BY score DESC, chunk_id ASC LIMIT ?`, args...)
	if err != nil {
		return nil, fmt.Errorf("knowledge keyword search failed: %w", err)
	}
	defer rows.Close()
	hits := make([]repository.KnowledgeHit, 0, limit)
	for rows.Next() {
		var hit repository.KnowledgeHit
		if err := rows.Scan(&hit.Chunk.ChunkID, &hit.Chunk.DocumentID, &hit.Chunk.Revision, &hit.Chunk.Sequence,
			&hit.Chunk.Title, &hit.Chunk.HeadingPath, &hit.Chunk.Text, &hit.Chunk.StartChar, &hit.Chunk.EndChar,
			&hit.Chunk.IndexStatus, &hit.Chunk.EmbeddingMode, &hit.Score); err != nil {
			return nil, fmt.Errorf("knowledge keyword scan failed: %w", err)
		}
		hit.Retrievers = []string{"keyword"}
		hits = append(hits, hit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("knowledge keyword search failed: %w", err)
	}
	return hits, nil
}

func (s KnowledgeChunkStore) ChunkByID(ctx context.Context, scopes []string, chunkID string) (repository.KnowledgeChunk, error) {
	var chunk repository.KnowledgeChunk
	if len(scopes) == 0 || chunkID == "" {
		return chunk, repository.ErrNotFound
	}
	placeholders := make([]string, len(scopes))
	args := make([]any, 0, len(scopes)+1)
	for i, scope := range scopes {
		placeholders[i] = "?"
		args = append(args, scope)
	}
	args = append(args, chunkID)
	err := s.DB.QueryRowContext(ctx, `SELECT chunk_id, document_id, revision, sequence, document_title, heading_path, body, start_char, end_char, index_status, embedding_model
 FROM knowledge_chunks WHERE active = 1 AND index_status = 'ready' AND owner_scope IN (`+strings.Join(placeholders, ",")+`) AND chunk_id = ?`, args...).
		Scan(&chunk.ChunkID, &chunk.DocumentID, &chunk.Revision, &chunk.Sequence, &chunk.Title, &chunk.HeadingPath,
			&chunk.Text, &chunk.StartChar, &chunk.EndChar, &chunk.IndexStatus, &chunk.EmbeddingMode)
	if errors.Is(err, sql.ErrNoRows) {
		return chunk, repository.ErrNotFound
	}
	if err != nil {
		return chunk, fmt.Errorf("knowledge chunk lookup failed: %w", err)
	}
	return chunk, nil
}

func (s KnowledgeChunkStore) ActiveChunkCount(ctx context.Context, documentID string) (int, error) {
	var count int
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM knowledge_chunks WHERE active = 1 AND document_id = ?`, documentID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("knowledge count failed: %w", err)
	}
	return count, nil
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}
