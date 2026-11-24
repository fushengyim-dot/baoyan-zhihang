package main

// knowledge-reindex rebuilds the chunk and vector index from teacher-published
// revisions. It is safe to run more than once: losing the index must never lose
// the reviewed原文.

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"group-platform/internal/adapter"
	"group-platform/internal/config"
	"group-platform/internal/repository"
	"group-platform/internal/service"
)

func main() {
	c, err := config.Load(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "configuration invalid")
		os.Exit(1)
	}
	db, err := adapter.OpenMySQL(c)
	if err != nil {
		fmt.Fprintln(os.Stderr, "database connection failed")
		os.Exit(1)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := adapter.MigrateN3(ctx, db); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	index, err := adapter.NewQdrantIndex(c.QdrantURL, 2048, &http.Client{Timeout: 10 * time.Second})
	if err != nil {
		fmt.Fprintln(os.Stderr, "vector index configuration invalid")
		os.Exit(1)
	}
	var embedder repository.Embedder
	if c.EmbeddingEnabled {
		gateway, err := adapter.NewEmbeddingGateway(adapter.EmbeddingGatewayConfig{
			BaseURL: c.EmbeddingBaseURL, Model: c.EmbeddingModel, APIKey: c.EmbeddingAPIKey,
			Dimension: c.EmbeddingDimension, TimeoutSeconds: c.EmbeddingTimeoutSeconds,
			MaxRetries: c.EmbeddingMaxRetries, AllowPrivateText: c.EmbeddingPrivateTextEnabled,
			DailyTokenBudget: c.EmbeddingDailyTokenBudget, Budget: adapter.EmbeddingBudgetStore{DB: db},
		}, &http.Client{Timeout: 20 * time.Second})
		if err != nil {
			fmt.Fprintln(os.Stderr, "embedding configuration invalid")
			os.Exit(1)
		}
		embedder = gateway
	}
	chunks := adapter.KnowledgeChunkStore{DB: db}
	indexer := service.KnowledgeIndex{
		Source: adapter.PublishedKnowledgeSource{DB: db}, Chunks: chunks,
		Vectors: index, Embedder: embedder, Model: c.EmbeddingModel, EmbedEnabled: c.EmbeddingEnabled,
	}
	docs, err := adapter.ListPublishedDocuments(ctx, db)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	failed := 0
	total := 0
	for _, id := range docs {
		if err := indexer.IndexDocument(ctx, id); err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "document %s: indexing failed\n", id)
			continue
		}
		count, _ := chunks.ActiveChunkCount(ctx, id)
		total += count
	}
	fmt.Printf("documents=%d indexed_chunks=%d failed=%d\n", len(docs), total, failed)
	if failed > 0 {
		os.Exit(1)
	}
}
