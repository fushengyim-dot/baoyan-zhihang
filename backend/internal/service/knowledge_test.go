package service

import (
	"context"
	"errors"
	"group-platform/internal/repository"
	"strings"
	"testing"
)

type fakeChunkStore struct {
	chunks map[string]repository.KnowledgeChunk
	active bool
	calls  int
}

func (f *fakeChunkStore) ReplaceDocumentChunks(context.Context, repository.KnowledgeDocument, []repository.KnowledgeChunk) error {
	return nil
}
func (f *fakeChunkStore) MarkChunkStatus(context.Context, string, string, string) error { return nil }
func (f *fakeChunkStore) DeactivateDocument(context.Context, string) error              { return nil }
func (f *fakeChunkStore) KeywordSearch(_ context.Context, scopes []string, _ string, limit int) ([]repository.KnowledgeHit, error) {
	f.calls++
	hits := make([]repository.KnowledgeHit, 0)
	for id, chunk := range f.chunks {
		if !strings.HasPrefix(id, "kw-") {
			continue
		}
		if !scopeAllowed(scopes, chunk) {
			continue
		}
		hits = append(hits, repository.KnowledgeHit{Chunk: chunk, Score: 1, Retrievers: []string{"keyword"}})
	}
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}
func (f *fakeChunkStore) ChunkByID(_ context.Context, scopes []string, id string) (repository.KnowledgeChunk, error) {
	chunk, ok := f.chunks[id]
	if !ok || !scopeAllowed(scopes, chunk) {
		return repository.KnowledgeChunk{}, repository.ErrNotFound
	}
	return chunk, nil
}
func (f *fakeChunkStore) ActiveChunkCount(context.Context, string) (int, error) {
	return len(f.chunks), nil
}

func scopeAllowed(scopes []string, chunk repository.KnowledgeChunk) bool {
	return chunk.IndexStatus == repository.ChunkStatusReady
}

type fakeVectorStore struct {
	ready   bool
	hits    []repository.VectorHit
	deleted []string
	upsert  []repository.VectorPoint
	filter  []string
}

func (f *fakeVectorStore) EnsureCollection(context.Context) error { return nil }
func (f *fakeVectorStore) UpsertPoints(_ context.Context, points []repository.VectorPoint) error {
	f.upsert = append(f.upsert, points...)
	return nil
}
func (f *fakeVectorStore) DeleteDocument(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return nil
}
func (f *fakeVectorStore) VectorSearch(_ context.Context, scopes []string, _ []float32, _ int, _ float64) ([]repository.VectorHit, error) {
	f.filter = scopes
	return f.hits, nil
}
func (f *fakeVectorStore) Ready(context.Context) error {
	if !f.ready {
		return repository.ErrVectorUnavailable
	}
	return nil
}

type fakeEmbedder struct {
	calls int
	fail  bool
}

func (f *fakeEmbedder) Embed(_ context.Context, _ string, private bool) ([]float32, int, error) {
	f.calls++
	if f.fail {
		return nil, 0, errors.New("embedding failed")
	}
	return []float32{1, 0}, 3, nil
}

func retrievalFixture() (KnowledgeRetrieval, *fakeChunkStore, *fakeVectorStore, *fakeEmbedder) {
	chunks := &fakeChunkStore{chunks: map[string]repository.KnowledgeChunk{
		"kw-1":  {ChunkID: "kw-1", DocumentID: "doc-1", Sequence: 1, Title: "招生简章", Text: "计算机学院升学要求", IndexStatus: repository.ChunkStatusReady},
		"vec-1": {ChunkID: "vec-1", DocumentID: "doc-2", Sequence: 2, Title: "项目说明", Text: "人工智能方向项目", IndexStatus: repository.ChunkStatusReady},
	}}
	vectors := &fakeVectorStore{ready: true, hits: []repository.VectorHit{{ChunkID: "vec-1", Score: 0.82}}}
	embedder := &fakeEmbedder{}
	r := KnowledgeRetrieval{Chunks: chunks, Vectors: vectors, Embedder: embedder, VectorEnabled: true, QueryEmbeddingAllowed: true}
	return r, chunks, vectors, embedder
}

func TestKeywordSearchNeverEmbedsTheQuery(t *testing.T) {
	r, _, _, embedder := retrievalFixture()
	result, err := r.Search(context.Background(), "student-1", SearchInput{Query: "计算机升学", Mode: RetrievalModeKeyword, TopK: 4})
	if err != nil {
		t.Fatal(err)
	}
	if embedder.calls != 0 {
		t.Fatalf("keyword mode called the embedding gateway %d times", embedder.calls)
	}
	if len(result.Citations) != 1 || result.Citations[0].ChunkID != "kw-1" || result.Citations[0].Ordinal != 1 {
		t.Fatalf("unexpected keyword citations: %+v", result.Citations)
	}
	if result.Citations[0].DocumentID != "doc-1" || result.Citations[0].StartChar != 0 {
		t.Fatal("citation lost its原文 pointer")
	}
}

func TestVectorModeUsesThresholdAndSkipsFailedChunks(t *testing.T) {
	r, chunks, vectors, _ := retrievalFixture()
	chunks.chunks["vec-1"] = repository.KnowledgeChunk{ChunkID: "vec-1", DocumentID: "doc-2", Sequence: 2, Title: "项目说明", Text: "人工智能方向项目", IndexStatus: repository.ChunkStatusFailed}
	vectors.hits = []repository.VectorHit{{ChunkID: "vec-1", Score: 0.82}, {ChunkID: "missing", Score: 0.9}}
	result, err := r.Search(context.Background(), "student-1", SearchInput{Query: "人工智能", Mode: RetrievalModeVector, TopK: 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Citations) != 0 {
		t.Fatalf("failed or missing chunks leaked into vector results: %+v", result.Citations)
	}
}

func TestHybridModeFusesBothLists(t *testing.T) {
	r, _, vectors, _ := retrievalFixture()
	result, err := r.Search(context.Background(), "student-1", SearchInput{Query: "计算机 人工智能", Mode: RetrievalModeHybrid, TopK: 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Citations) != 2 {
		t.Fatalf("hybrid lost a list: %+v", result.Citations)
	}
	seen := map[string]bool{}
	for _, citation := range result.Citations {
		seen[citation.ChunkID] = true
		if len(citation.Retrievers) == 0 {
			t.Fatal("hybrid citation lost its retriever provenance")
		}
	}
	if !seen["kw-1"] || !seen["vec-1"] {
		t.Fatalf("hybrid missing a source list: %+v", seen)
	}
	if vectors.filter[0] != repository.ScopePlatform || vectors.filter[1] != "student-1" {
		t.Fatalf("scope was not derived from the actor: %+v", vectors.filter)
	}
}

func TestVectorModesReturnRealUnavailableWhenIndexIsDown(t *testing.T) {
	r, _, vectors, _ := retrievalFixture()
	vectors.ready = false
	for _, mode := range []string{RetrievalModeVector, RetrievalModeHybrid} {
		if _, err := r.Search(context.Background(), "student-1", SearchInput{Query: "计算机", Mode: mode, TopK: 4}); !errors.Is(err, repository.ErrVectorUnavailable) {
			t.Fatalf("%s mode did not report a real dependency failure: %v", mode, err)
		}
	}
	result, err := r.Search(context.Background(), "student-1", SearchInput{Query: "计算机", Mode: RetrievalModeKeyword, TopK: 4})
	if err != nil || len(result.Citations) != 1 {
		t.Fatalf("keyword fallback failed while the vector index was down: %+v %v", result, err)
	}
}

func TestVectorModesRefuseUnapprovedQueryEmbedding(t *testing.T) {
	r, _, _, embedder := retrievalFixture()
	r.QueryEmbeddingAllowed = false
	if _, err := r.Search(context.Background(), "student-1", SearchInput{Query: "计算机", Mode: RetrievalModeVector, TopK: 4}); !errors.Is(err, ErrVectorModeDisabled) {
		t.Fatalf("vector mode sent a query without approval: %v", err)
	}
	if embedder.calls != 0 {
		t.Fatal("query text was sent to the gateway without approval")
	}
}

func TestNoEvidenceProducesEmptyCitationsWithoutEmbedding(t *testing.T) {
	chunks := &fakeChunkStore{chunks: map[string]repository.KnowledgeChunk{}}
	vectors := &fakeVectorStore{ready: true}
	embedder := &fakeEmbedder{}
	r := KnowledgeRetrieval{Chunks: chunks, Vectors: vectors, Embedder: embedder, VectorEnabled: true, QueryEmbeddingAllowed: true}
	result, err := r.Search(context.Background(), "student-2", SearchInput{Query: "不存在的主题", Mode: RetrievalModeKeyword, TopK: 4})
	if err != nil {
		t.Fatal(err)
	}
	if result.Citations == nil || len(result.Citations) != 0 {
		t.Fatalf("expected an empty citation list: %+v", result)
	}
	if embedder.calls != 0 {
		t.Fatal("no-evidence search called the gateway")
	}
}

func TestIndexerKeepsTextWhenEmbeddingFails(t *testing.T) {
	doc := repository.KnowledgeDocument{ID: "doc-9", Revision: 1, Title: "招生说明", Text: strings.Repeat("计算机学院接收升学生。", 100)}
	store := &indexStore{}
	vectors := &fakeVectorStore{ready: true}
	idx := KnowledgeIndex{Source: staticSource{doc}, Chunks: store, Vectors: vectors, Embedder: &fakeEmbedder{fail: true}, Model: "course-embedding", EmbedEnabled: true}
	if err := idx.IndexDocument(context.Background(), "doc-9"); err != nil {
		t.Fatal(err)
	}
	if len(store.docs) == 0 || store.docs[0].Text == "" || store.docs[0].StartChar < 0 {
		t.Fatal("原文 chunks were not retained")
	}
	if store.statuses == nil || len(store.statuses) == 0 {
		t.Fatal("failed chunks were not recorded")
	}
	for _, status := range store.statuses {
		if status != repository.ChunkStatusFailed {
			t.Fatalf("chunk status=%s, want failed", status)
		}
	}
	if len(vectors.upsert) != 0 {
		t.Fatal("a partial vector was stored")
	}
}

func TestIndexerWritesPointsForEveryChunk(t *testing.T) {
	doc := repository.KnowledgeDocument{ID: "doc-10", Revision: 2, Title: "招生说明", Text: strings.Repeat("接收升学生并组织面试。", 80)}
	store := &indexStore{}
	vectors := &fakeVectorStore{ready: true}
	idx := KnowledgeIndex{Source: staticSource{doc}, Chunks: store, Vectors: vectors, Embedder: &fakeEmbedder{}, Model: "course-embedding", EmbedEnabled: true}
	if err := idx.IndexDocument(context.Background(), "doc-10"); err != nil {
		t.Fatal(err)
	}
	if len(vectors.upsert) != len(store.docs) || len(vectors.upsert) == 0 {
		t.Fatalf("points=%d chunks=%d", len(vectors.upsert), len(store.docs))
	}
	for _, point := range vectors.upsert {
		if point.Scope != repository.ScopePlatform || point.Vector == nil || point.DocumentID != "doc-10" {
			t.Fatalf("bad point payload: %+v", point)
		}
	}
}

type staticSource struct{ doc repository.KnowledgeDocument }

func (s staticSource) PublishedDocument(context.Context, string) (repository.KnowledgeDocument, error) {
	return s.doc, nil
}

type indexStore struct {
	docs     []repository.KnowledgeChunk
	statuses []string
}

func (s *indexStore) ReplaceDocumentChunks(_ context.Context, _ repository.KnowledgeDocument, chunks []repository.KnowledgeChunk) error {
	s.docs = append([]repository.KnowledgeChunk(nil), chunks...)
	return nil
}
func (s *indexStore) MarkChunkStatus(_ context.Context, _ string, status, _ string) error {
	s.statuses = append(s.statuses, status)
	return nil
}
func (s *indexStore) DeactivateDocument(context.Context, string) error { return nil }
func (s *indexStore) KeywordSearch(context.Context, []string, string, int) ([]repository.KnowledgeHit, error) {
	return nil, nil
}
func (s *indexStore) ChunkByID(context.Context, []string, string) (repository.KnowledgeChunk, error) {
	return repository.KnowledgeChunk{}, repository.ErrNotFound
}
func (s *indexStore) ActiveChunkCount(context.Context, string) (int, error) { return len(s.docs), nil }
