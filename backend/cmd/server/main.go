package main

import (
	"context"
	"encoding/json"
	"fmt"
	"group-platform/internal/adapter"
	"group-platform/internal/config"
	"group-platform/internal/handler"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const embeddingDimension = 2048

func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
func run() error {
	c, e := config.Load(os.Getenv)
	if e != nil {
		return e
	}
	if len(os.Args) > 1 && os.Args[1] == "probe" {
		client := http.Client{Timeout: 3 * time.Second}
		_, port, _ := net.SplitHostPort(c.HTTPAddr)
		r, e := client.Get("http://" + net.JoinHostPort("127.0.0.1", port) + "/health")
		if e != nil {
			return fmt.Errorf("not ready")
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			return fmt.Errorf("not ready")
		}
		return nil
	}
	if len(os.Args) > 1 && os.Args[1] == "account" {
		if !c.AccountAuthEnabled {
			return fmt.Errorf("account maintenance requires ACCOUNT_AUTH_ENABLED in local/test mode")
		}
		return runAccountAdmin(c)
	}
	db, e := adapter.OpenMySQL(c)
	if e != nil {
		return e
	}
	defer db.Close()
	if len(os.Args) > 1 && os.Args[1] == "teacher-originals" {
		if len(os.Args) != 3 || os.Args[2] != "reconcile" || !c.AccountAuthEnabled || c.TeacherSourceDir == "" {
			return fmt.Errorf("invalid reconciliation configuration")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		report, err := adapter.ReconcileTeacherOriginals(ctx, db, c.TeacherSourceDir)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(report)
	}
	if c.SyntheticAuthEnabled || c.AccountAuthEnabled {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		if e := adapter.MigrateN3(ctx, db); e != nil {
			cancel()
			return e
		}
		cancel()
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	svc := service.Service{Version: c.Version, MySQL: adapter.SQLProbe{DB: db}, Qdrant: adapter.HTTPProbe{URL: c.QdrantURL, Client: client}, Now: time.Now}
	syntheticPublicData := adapter.NewSyntheticPublicInformation()
	publicInfo := service.PublicInformation{Repository: syntheticPublicData, Now: time.Now}
	publicInstitutions := service.PublicInstitutionDirectory{Repository: syntheticPublicData}
	baseHandler := handler.WithOpenAPI(handler.NewWithPublicData(svc, publicInfo, publicInstitutions, logger))
	accountStore := &adapter.AccountStore{DB: db}
	accounts := service.Accounts{Store: accountStore}
	baseHandler = handler.WithTeacherCatalog(baseHandler, accounts, service.TeacherCatalog{Store: adapter.TeacherCatalogStore{DB: db}})
	if c.SyntheticAuthEnabled {
		baseHandler = handler.WithN3(baseHandler, true, service.N3{Store: adapter.N3Store{DB: db}, Catalog: adapter.TeacherCatalogStore{DB: db}}, logger)
	}
	if c.AccountAuthEnabled {
		accountN3 := service.N3{Store: service.AccountSessionStore{N3Store: adapter.N3Store{DB: db}, Accounts: accountStore}, Catalog: adapter.TeacherCatalogStore{DB: db}}
		baseHandler = handler.WithAccountAuth(baseHandler, true, accounts, accountN3, logger)
		baseHandler = handler.WithTeacherCatalog(baseHandler, accounts, service.TeacherCatalog{Store: adapter.TeacherCatalogStore{DB: db}})
		vectorIndex, err := adapter.NewQdrantIndex(c.QdrantURL, embeddingDimension, client)
		if err != nil {
			return err
		}
		var embedder repository.Embedder
		if c.EmbeddingEnabled {
			gateway, err := adapter.NewEmbeddingGateway(adapter.EmbeddingGatewayConfig{
				BaseURL: c.EmbeddingBaseURL, Model: c.EmbeddingModel, APIKey: c.EmbeddingAPIKey,
				Dimension: c.EmbeddingDimension, TimeoutSeconds: c.EmbeddingTimeoutSeconds,
				MaxRetries: c.EmbeddingMaxRetries, AllowPrivateText: c.EmbeddingPrivateTextEnabled,
				DailyTokenBudget: c.EmbeddingDailyTokenBudget, Budget: adapter.EmbeddingBudgetStore{DB: db},
			}, client)
			if err != nil {
				return err
			}
			embedder = gateway
		}
		chunks := adapter.KnowledgeChunkStore{DB: db}
		indexer := service.KnowledgeIndex{
			Source: adapter.PublishedKnowledgeSource{DB: db}, Chunks: chunks, Vectors: vectorIndex,
			Embedder: embedder, Model: c.EmbeddingModel, EmbedEnabled: c.EmbeddingEnabled,
		}
		retrieval := service.KnowledgeRetrieval{
			Classes: accountStore, Chunks: chunks, Vectors: vectorIndex, Embedder: embedder,
			VectorEnabled: c.EmbeddingEnabled, QueryEmbeddingAllowed: c.EmbeddingPrivateTextEnabled,
		}
		baseHandler = handler.WithKnowledgeSearch(baseHandler, accounts, retrieval, chunks, retrieval)
		if c.ChatEnabled {
			chatGateway, err := adapter.NewChatGateway(adapter.ChatGatewayConfig{
				BaseURL: c.ChatBaseURL, Model: c.ChatModel, APIKey: c.ChatAPIKey,
				Timeout: time.Duration(c.ChatTimeoutSeconds) * time.Second, MaxTokens: c.ChatMaxTokens,
			})
			if err != nil {
				return err
			}
			assistant := adapter.AssistantStore{DB: db}
			mcpStore := adapter.MCPStore{DB: db, TokenKey: []byte(c.MCPTokenKey)}
			mcpRegistry := service.MCPRegistry{Store: mcpStore, Client: adapter.NewMCPClient(10 * time.Second), Token: c.MCPAuthToken, MaxCalls: 2, MaxTurns: 1}
			chatSvc := service.Chat{
				Sessions: adapter.ChatStore{DB: db}, Assistant: assistant,
				Retrieval: retrieval, Gateway: chatGateway, Planner: chatGateway,
				MCP: &mcpRegistry, MaxTokens: c.ChatMaxTokens, MaxToolCalls: 2,
			}
			baseHandler = handler.WithChat(baseHandler, accounts, chatSvc, assistant, &mcpRegistry, logger)
			baseHandler = handler.WithMCP(baseHandler, accounts, mcpRegistry, logger)
		}
		if c.TeacherSourceDir != "" {
			pdf, err := adapter.NewTeacherPDF()
			if err != nil {
				return err
			}
			defer pdf.Close()
			ocr := adapter.TesseractTeacherOCR{Executable: c.TeacherOCRExecutable, TempDir: c.TeacherSourceDir, ScaleDivisor: c.TeacherOCRScaleDivisor}
			if err := os.MkdirAll(c.TeacherSourceDir, 0700); err != nil {
				return fmt.Errorf("teacher storage unavailable")
			}
			info, err := os.Stat(c.TeacherOCRExecutable)
			if err != nil || !info.Mode().IsRegular() {
				return fmt.Errorf("teacher OCR unavailable")
			}
			baseHandler = handler.WithTeacherUpload(baseHandler, accounts, service.TeacherUpload{
				Files: adapter.TeacherOriginalStager{Root: c.TeacherSourceDir}, Store: adapter.TeacherUploadStore{DB: db, Root: c.TeacherSourceDir}, OCR: ocr, Documents: adapter.TeacherDocuments{OCR: ocr, PDF: pdf},
			})
			baseHandler = handler.WithTeacherAsyncUpload(baseHandler, c.TeacherAsyncEnabled, accounts, service.TeacherAsyncUpload{Files: adapter.TeacherOriginalStager{Root: c.TeacherSourceDir}, Originals: adapter.TeacherExtractionOriginalReader{Root: c.TeacherSourceDir}, Store: adapter.ExtractionStore{DB: db}})
			baseHandler = handler.WithTeacherReviews(baseHandler, accounts, service.TeacherReviews{Store: adapter.TeacherReviewStore{DB: db}, Originals: adapter.TeacherUploadStore{DB: db, Root: c.TeacherSourceDir}, Indexer: indexer})
		}
	}
	baseHandler = handler.WithAudit(handler.WithSameOrigin(baseHandler), accounts, logger, adapter.N3Store{DB: db})
	srv := &http.Server{Addr: c.HTTPAddr, Handler: baseHandler, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 35 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	listener, err := net.Listen("tcp", c.HTTPAddr)
	if err != nil {
		return fmt.Errorf("server startup failed")
	}
	return serve(ctx, srv, listener)
}

func serve(ctx context.Context, srv *http.Server, listener net.Listener) error {
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	select {
	case e := <-done:
		if e != http.ErrServerClosed {
			return fmt.Errorf("server startup failed")
		}
		return nil
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
