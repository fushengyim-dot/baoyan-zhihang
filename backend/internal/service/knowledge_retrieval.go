package service

import (
	"context"
	"errors"
	"group-platform/internal/repository"
	"sort"
	"strings"
	"unicode/utf8"
)

var ErrVectorModeDisabled = errors.New("vector retrieval is not enabled")

type SearchInput struct {
	Query string
	Mode  string
	TopK  int
	Role  string
}

type SearchCitation struct {
	Ordinal     int      `json:"ordinal"`
	ChunkID     string   `json:"chunk_id"`
	DocumentID  string   `json:"document_id"`
	Title       string   `json:"title"`
	HeadingPath string   `json:"heading_path"`
	Sequence    int      `json:"sequence"`
	Excerpt     string   `json:"excerpt"`
	StartChar   int      `json:"start_char"`
	EndChar     int      `json:"end_char"`
	Score       float64  `json:"score"`
	Retrievers  []string `json:"retrievers"`
}

type SearchResult struct {
	Mode      string           `json:"mode"`
	Citations []SearchCitation `json:"citations"`
}

// KnowledgeRetrieval implements keyword, vector and hybrid retrieval. Only the
// authenticated actor's scope is ever searched; the scope never comes from the
// request body.
type KnowledgeRetrieval struct {
	Classes               repository.ClassDirectory
	Chunks                repository.KnowledgeChunkStore
	Vectors               repository.KnowledgeVectorStore
	Embedder              repository.Embedder
	VectorEnabled         bool
	QueryEmbeddingAllowed bool
	Threshold             float64
	RRFK                  int
}

func (r KnowledgeRetrieval) Scopes(ctx context.Context, actor string, role string) []string {
	if strings.TrimSpace(actor) == "" {
		return nil
	}
	scopes := []string{repository.ScopePlatform, actor}
	if role == "teacher" {
		scopes = append(scopes, repository.ScopeTeacher)
	}
	if r.Classes != nil {
		if code, err := r.Classes.ClassOf(ctx, actor); err == nil && strings.TrimSpace(code) != "" {
			scopes = append(scopes, repository.ScopeClassPrefix+strings.TrimSpace(code))
		}
	}
	return scopes
}

func (r KnowledgeRetrieval) Search(ctx context.Context, actor string, in SearchInput) (SearchResult, error) {
	if r.Chunks == nil || strings.TrimSpace(in.Query) == "" || !utf8.ValidString(in.Query) || utf8.RuneCountInString(in.Query) > MaxSearchQueryRunes {
		return SearchResult{}, ErrKnowledgeInvalid
	}
	mode := in.Mode
	if mode == "" {
		mode = RetrievalModeHybrid
	}
	if mode != RetrievalModeKeyword && mode != RetrievalModeVector && mode != RetrievalModeHybrid {
		return SearchResult{}, ErrKnowledgeInvalid
	}
	topK := in.TopK
	if topK == 0 {
		topK = 4
	}
	if topK < 1 || topK > MaxSearchResults {
		return SearchResult{}, ErrKnowledgeInvalid
	}
	scopes := r.Scopes(ctx, actor, in.Role)
	if len(scopes) == 0 {
		return SearchResult{}, ErrKnowledgeInvalid
	}
	switch mode {
	case RetrievalModeKeyword:
		hits, err := r.Chunks.KeywordSearch(ctx, scopes, in.Query, topK)
		if err != nil {
			return SearchResult{}, err
		}
		return SearchResult{Mode: mode, Citations: toCitations(hits, topK)}, nil
	case RetrievalModeVector:
		hits, err := r.vectorHits(ctx, scopes, in.Query, topK)
		if err != nil {
			return SearchResult{}, err
		}
		return SearchResult{Mode: mode, Citations: toCitations(hits, topK)}, nil
	default:
		if !r.VectorEnabled || !r.QueryEmbeddingAllowed || r.Embedder == nil || r.Vectors == nil {
			return SearchResult{}, ErrVectorModeDisabled
		}
		keywordHits, err := r.Chunks.KeywordSearch(ctx, scopes, in.Query, topK)
		if err != nil {
			return SearchResult{}, err
		}
		vectorHits, err := r.vectorHits(ctx, scopes, in.Query, topK)
		if err != nil {
			return SearchResult{}, err
		}
		return SearchResult{Mode: mode, Citations: toCitations(fuseRRF(r.rrfK(), keywordHits, vectorHits), topK)}, nil
	}
}

func (r KnowledgeRetrieval) vectorHits(ctx context.Context, scopes []string, query string, topK int) ([]repository.KnowledgeHit, error) {
	if !r.VectorEnabled || r.Embedder == nil || r.Vectors == nil {
		return nil, ErrVectorModeDisabled
	}
	if !r.QueryEmbeddingAllowed {
		return nil, ErrVectorModeDisabled
	}
	if err := r.Vectors.Ready(ctx); err != nil {
		return nil, err
	}
	vector, _, err := r.Embedder.Embed(ctx, query, true)
	if err != nil {
		return nil, err
	}
	raw, err := r.Vectors.VectorSearch(ctx, scopes, vector, topK, r.threshold())
	if err != nil {
		return nil, err
	}
	hits := make([]repository.KnowledgeHit, 0, len(raw))
	for _, item := range raw {
		chunk, err := r.Chunks.ChunkByID(ctx, scopes, item.ChunkID)
		if errors.Is(err, repository.ErrNotFound) {
			// A withdrawn or re-revisioned point must never leak; skip it.
			continue
		}
		if err != nil {
			return nil, err
		}
		if chunk.IndexStatus != repository.ChunkStatusReady {
			continue
		}
		hits = append(hits, repository.KnowledgeHit{Chunk: chunk, Score: item.Score, Retrievers: []string{"vector"}})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	return hits, nil
}

func (r KnowledgeRetrieval) threshold() float64 {
	if r.Threshold <= 0 {
		return DefaultVectorThreshold
	}
	return r.Threshold
}

func (r KnowledgeRetrieval) rrfK() int {
	if r.RRFK <= 0 {
		return DefaultRRFK
	}
	return r.RRFK
}

// fuseRRF merges ranked lists with reciprocal rank fusion.
func fuseRRF(k int, lists ...[]repository.KnowledgeHit) []repository.KnowledgeHit {
	scores := map[string]float64{}
	chunks := map[string]repository.KnowledgeChunk{}
	retrievers := map[string][]string{}
	order := make([]string, 0)
	for _, list := range lists {
		for rank, hit := range list {
			id := hit.Chunk.ChunkID
			if _, ok := chunks[id]; !ok {
				order = append(order, id)
			}
			chunks[id] = hit.Chunk
			scores[id] += 1.0 / float64(k+rank+1)
			seen := retrievers[id]
			duplicate := false
			for _, name := range hit.Retrievers {
				for _, prior := range seen {
					if prior == name {
						duplicate = true
					}
				}
			}
			if !duplicate {
				retrievers[id] = append(seen, hit.Retrievers...)
			}
		}
	}
	merged := make([]repository.KnowledgeHit, 0, len(order))
	for _, id := range order {
		merged = append(merged, repository.KnowledgeHit{Chunk: chunks[id], Score: scores[id], Retrievers: retrievers[id]})
	}
	sort.SliceStable(merged, func(i, j int) bool { return merged[i].Score > merged[j].Score })
	return merged
}

func toCitations(hits []repository.KnowledgeHit, topK int) []SearchCitation {
	if len(hits) > topK {
		hits = hits[:topK]
	}
	citations := make([]SearchCitation, 0, len(hits))
	for i, hit := range hits {
		excerpt := hit.Chunk.Text
		if utf8.RuneCountInString(excerpt) > excerptRunes {
			excerpt = string([]rune(excerpt)[:excerptRunes]) + "…"
		}
		citations = append(citations, SearchCitation{
			Ordinal: i + 1, ChunkID: hit.Chunk.ChunkID, DocumentID: hit.Chunk.DocumentID,
			Title: hit.Chunk.Title, HeadingPath: hit.Chunk.HeadingPath, Sequence: hit.Chunk.Sequence, Excerpt: excerpt,
			StartChar: hit.Chunk.StartChar, EndChar: hit.Chunk.EndChar,
			Score: hit.Score, Retrievers: hit.Retrievers,
		})
	}
	return citations
}
