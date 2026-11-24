package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"group-platform/internal/repository"
	"strings"
	"unicode/utf8"
)

var ErrKnowledgeInvalid = errors.New("invalid knowledge request")

const (
	RetrievalModeKeyword = "keyword"
	RetrievalModeVector  = "vector"
	RetrievalModeHybrid  = "hybrid"

	DefaultVectorThreshold = 0.35
	DefaultRRFK            = 60
	MaxSearchResults       = 20
	MaxSearchQueryRunes    = 200
	excerptRunes           = 600
)

// KnowledgeIndex writes reviewed text into chunks and, when configured, into
// the vector index. A failed embedding keeps the原文 and marks the chunk
// failed instead of storing a partial vector.
type KnowledgeIndex struct {
	Source       repository.KnowledgeSource
	Chunks       repository.KnowledgeChunkStore
	Vectors      repository.KnowledgeVectorStore
	Embedder     repository.Embedder
	Model        string
	EmbedEnabled bool
}

func (k KnowledgeIndex) IndexDocument(ctx context.Context, documentID string) error {
	if k.Source == nil || k.Chunks == nil || strings.TrimSpace(documentID) == "" {
		return ErrKnowledgeInvalid
	}
	doc, err := k.Source.PublishedDocument(ctx, documentID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(doc.Text) == "" || utf8.RuneCountInString(doc.Text) > 256<<10 {
		return ErrKnowledgeInvalid
	}
	if doc.Scope == "" {
		doc.Scope = repository.ScopePlatform
	}
	_, sliced, err := ChunkDocument(doc.Text, ChunkOptions{Strategy: "auto"})
	if err != nil {
		return ErrKnowledgeInvalid
	}
	chunks := make([]repository.KnowledgeChunk, 0, len(sliced))
	for _, item := range sliced {
		id, err := newChunkID()
		if err != nil {
			return err
		}
		chunks = append(chunks, repository.KnowledgeChunk{
			ChunkID: id, DocumentID: doc.ID, Revision: doc.Revision, Sequence: item.Sequence,
			Title: doc.Title, HeadingPath: strings.Join(item.HeadingPath, " / "),
			Text: item.Text, StartChar: item.StartChar, EndChar: item.EndChar,
			IndexStatus: repository.ChunkStatusPending,
		})
	}
	if len(chunks) == 0 {
		return ErrKnowledgeInvalid
	}
	if err := k.Chunks.ReplaceDocumentChunks(ctx, doc, chunks); err != nil {
		return err
	}
	if !k.EmbedEnabled || k.Embedder == nil || k.Vectors == nil {
		return nil
	}
	if err := k.Vectors.EnsureCollection(ctx); err != nil {
		for _, chunk := range chunks {
			_ = k.Chunks.MarkChunkStatus(ctx, chunk.ChunkID, repository.ChunkStatusFailed, "")
		}
		return nil
	}
	points := make([]repository.VectorPoint, 0, len(chunks))
	for _, chunk := range chunks {
		vector, _, err := k.Embedder.Embed(ctx, chunk.Text, false)
		if err != nil {
			_ = k.Chunks.MarkChunkStatus(ctx, chunk.ChunkID, repository.ChunkStatusFailed, "")
			continue
		}
		points = append(points, repository.VectorPoint{
			ChunkID: chunk.ChunkID, DocumentID: doc.ID, Revision: doc.Revision,
			Sequence: chunk.Sequence, Scope: doc.Scope, Vector: vector,
		})
	}
	if len(points) > 0 {
		if err := k.Vectors.UpsertPoints(ctx, points); err != nil {
			for _, point := range points {
				_ = k.Chunks.MarkChunkStatus(ctx, point.ChunkID, repository.ChunkStatusFailed, "")
			}
			return nil
		}
		for _, point := range points {
			_ = k.Chunks.MarkChunkStatus(ctx, point.ChunkID, repository.ChunkStatusReady, k.Model)
		}
	}
	return nil
}

func (k KnowledgeIndex) WithdrawDocument(ctx context.Context, documentID string) error {
	if k.Chunks == nil || strings.TrimSpace(documentID) == "" {
		return ErrKnowledgeInvalid
	}
	if err := k.Chunks.DeactivateDocument(ctx, documentID); err != nil {
		return err
	}
	if k.Vectors != nil {
		if err := k.Vectors.DeleteDocument(ctx, documentID); err != nil {
			return err
		}
	}
	return nil
}

func newChunkID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	parts := []string{hex.EncodeToString(b[0:4]), hex.EncodeToString(b[4:6]), hex.EncodeToString(b[6:8]), hex.EncodeToString(b[8:10]), hex.EncodeToString(b[10:16])}
	return strings.Join(parts, "-"), nil
}
