package repository

import (
	"context"
	"errors"
)

var ErrVectorUnavailable = errors.New("vector index unavailable")

// KnowledgeDocument is the immutable, reviewed text that may be indexed.
// Only teacher-published revisions may become searchable.
type KnowledgeDocument struct {
	ID       string
	Revision int
	Title    string
	Text     string
	Scope    string
}

// KnowledgeChunk is one retrievable slice. Its source offsets point back into
// KnowledgeDocument.Text so a hit can always be traced to the reviewed原文.
type KnowledgeChunk struct {
	ChunkID       string `json:"chunk_id"`
	DocumentID    string `json:"document_id"`
	Revision      int    `json:"revision"`
	Sequence      int    `json:"sequence"`
	Title         string `json:"document_title"`
	HeadingPath   string `json:"heading_path"`
	Text          string `json:"body"`
	StartChar     int    `json:"start_char"`
	EndChar       int    `json:"end_char"`
	IndexStatus   string `json:"index_status"`
	EmbeddingMode string `json:"embedding_mode"`
}

type KnowledgeHit struct {
	Chunk      KnowledgeChunk
	Score      float64
	Retrievers []string
}

const (
	ChunkStatusPending = "pending"
	ChunkStatusReady   = "ready"
	ChunkStatusFailed  = "failed"

	// ScopePlatform marks knowledge published for every authenticated account.
	ScopePlatform = "platform"
	// ScopeClass prefixes a class-scoped knowledge owner; students only search
	// platform plus their own class.
	ScopeClassPrefix = "class:"
	// ScopeTeacher marks material that stays inside the teacher workspace.
	ScopeTeacher = "teachers"
)

// KnowledgeChunkStore owns chunk text, provenance and every fallback read.
// ClassDirectory resolves the class dimension of an account, so knowledge
// scopes can be computed from the authenticated actor instead of input.
type ClassDirectory interface {
	ClassOf(ctx context.Context, accountID string) (string, error)
}

type KnowledgeChunkStore interface {
	ReplaceDocumentChunks(context.Context, KnowledgeDocument, []KnowledgeChunk) error
	MarkChunkStatus(context.Context, string, string, string) error
	DeactivateDocument(context.Context, string) error
	KeywordSearch(context.Context, []string, string, int) ([]KnowledgeHit, error)
	ChunkByID(context.Context, []string, string) (KnowledgeChunk, error)
	ActiveChunkCount(context.Context, string) (int, error)
}

// KnowledgeSource exposes the reviewed text of a published document.
type KnowledgeSource interface {
	PublishedDocument(context.Context, string) (KnowledgeDocument, error)
}

// KnowledgeVectorStore is the Qdrant side of the index. It stores no text.
type KnowledgeVectorStore interface {
	EnsureCollection(context.Context) error
	UpsertPoints(context.Context, []VectorPoint) error
	DeleteDocument(context.Context, string) error
	VectorSearch(context.Context, []string, []float32, int, float64) ([]VectorHit, error)
	Ready(context.Context) error
}

type VectorPoint struct {
	ChunkID    string
	DocumentID string
	Revision   int
	Sequence   int
	Scope      string
	Vector     []float32
}

type VectorHit struct {
	ChunkID string
	Score   float64
}

// Embedder turns text into a fixed-dimension vector. Implementations must
// never log or persist the input text.
type Embedder interface {
	Embed(context.Context, string, bool) ([]float32, int, error)
}
