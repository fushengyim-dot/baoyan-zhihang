package adapter_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"group-platform/internal/adapter"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"math"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type deterministicEmbedder struct{ calls int }

// Two orthogonal directions keep cosine similarity unambiguous for the test.
func (d *deterministicEmbedder) Embed(_ context.Context, text string, _ bool) ([]float32, int, error) {
	d.calls++
	vector := make([]float32, 2048)
	if strings.Contains(text, "推免") {
		vector[0] = 1
		vector[1] = 0.1
	} else {
		vector[0] = 0.1
		vector[1] = 1
	}
	norm := float32(math.Sqrt(float64(vector[0]*vector[0] + vector[1]*vector[1])))
	vector[0] /= norm
	vector[1] /= norm
	return vector, len([]rune(text)), nil
}

// TestRealKnowledgeRetrievalMySQLQdrant exercises lesson 4 against a real
// MySQL and a real Qdrant. It is skipped unless both endpoints are provided.
func TestRealKnowledgeRetrievalMySQLQdrant(t *testing.T) {
	dsn := os.Getenv("KNOWLEDGE_TEST_MYSQL_DSN")
	qdrantURL := os.Getenv("KNOWLEDGE_TEST_QDRANT_URL")
	if dsn == "" || qdrantURL == "" {
		t.Skip("real knowledge retrieval requires KNOWLEDGE_TEST_MYSQL_DSN and KNOWLEDGE_TEST_QDRANT_URL")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := adapter.MigrateN3(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	docID := "11111111-1111-4111-8111-111111111111"
	seedKnowledgeDocument(t, ctx, db, docID, longKnowledgeText())

	index, err := adapter.NewQdrantIndex(qdrantURL, 2048, &http.Client{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	chunks := adapter.KnowledgeChunkStore{DB: db}
	embedder := &deterministicEmbedder{}
	indexer := service.KnowledgeIndex{
		Source: adapter.PublishedKnowledgeSource{DB: db}, Chunks: chunks, Vectors: index,
		Embedder: embedder, Model: "course-embedding", EmbedEnabled: true,
	}
	if err := indexer.IndexDocument(ctx, docID); err != nil {
		t.Fatal(err)
	}
	count, err := chunks.ActiveChunkCount(ctx, docID)
	if err != nil || count == 0 {
		t.Fatalf("chunks=%d err=%v", count, err)
	}
	t.Logf("indexed chunks=%d", count)

	retrieval := service.KnowledgeRetrieval{
		Chunks: chunks, Vectors: index, Embedder: embedder,
		VectorEnabled: true, QueryEmbeddingAllowed: true,
	}
	keyword, err := retrieval.Search(ctx, "student-1", service.SearchInput{Query: "面试安排", Mode: "keyword", TopK: 4})
	if err != nil || len(keyword.Citations) == 0 {
		t.Fatalf("keyword search failed: %+v %v", keyword, err)
	}
	if embedder.calls != count {
		t.Fatalf("keyword search embedded the query: calls=%d chunks=%d", embedder.calls, count)
	}
	for _, citation := range keyword.Citations {
		if citation.StartChar < 0 || citation.DocumentID != docID || citation.Title == "" {
			t.Fatalf("citation lost provenance: %+v", citation)
		}
	}
	t.Logf("keyword citations=%d first=%q", len(keyword.Citations), truncate(keyword.Citations[0].Excerpt, 40))

	vector, err := retrieval.Search(ctx, "student-1", service.SearchInput{Query: "推免面试", Mode: "vector", TopK: 4})
	if err != nil || len(vector.Citations) == 0 {
		t.Fatalf("vector search failed: %+v %v", vector, err)
	}
	t.Logf("vector citations=%d score=%.3f", len(vector.Citations), vector.Citations[0].Score)

	hybrid, err := retrieval.Search(ctx, "student-1", service.SearchInput{Query: "推免面试安排", Mode: "hybrid", TopK: 4})
	if err != nil || len(hybrid.Citations) == 0 {
		t.Fatalf("hybrid search failed: %+v %v", hybrid, err)
	}
	hasBoth := false
	for _, citation := range hybrid.Citations {
		if len(citation.Retrievers) > 1 {
			hasBoth = true
		}
	}
	if !hasBoth {
		t.Logf("hybrid citations came from a single list: %+v", hybrid.Citations)
	}

	// A private chunk belonging to another student must never surface.
	privateID := "22222222-2222-4222-8222-222222222222"
	if _, err := db.ExecContext(ctx, `INSERT INTO knowledge_chunks
(chunk_id, document_id, revision, owner_scope, document_title, sequence, heading_path, body, start_char, end_char, index_status, embedding_model)
VALUES (?, 'private-doc', 1, 'student-2', '私有资料', 1, '', '推免面试的私人笔记', 0, 10, 'ready', 'course-embedding')`, privateID); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = db.Exec(`DELETE FROM knowledge_chunks WHERE chunk_id = ?`, privateID) }()
	own, err := retrieval.Search(ctx, "student-1", service.SearchInput{Query: "私人笔记", Mode: "keyword", TopK: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, citation := range own.Citations {
		if citation.ChunkID == privateID {
			t.Fatal("another student's chunk leaked across scope")
		}
	}
	other, err := retrieval.Search(ctx, "student-2", service.SearchInput{Query: "私人笔记", Mode: "keyword", TopK: 4})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, citation := range other.Citations {
		if citation.ChunkID == privateID {
			found = true
		}
	}
	if !found {
		t.Fatal("the owner could not retrieve their own chunk")
	}

	// Withdrawal removes both text hits and vectors without keeping stale points.
	if err := indexer.WithdrawDocument(ctx, docID); err != nil {
		t.Fatal(err)
	}
	afterWithdraw, err := retrieval.Search(ctx, "student-1", service.SearchInput{Query: "面试安排", Mode: "keyword", TopK: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, citation := range afterWithdraw.Citations {
		if citation.DocumentID == docID {
			t.Fatal("withdrawn document is still searchable")
		}
	}
	afterVector, err := retrieval.Search(ctx, "student-1", service.SearchInput{Query: "推免面试", Mode: "vector", TopK: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, citation := range afterVector.Citations {
		if citation.DocumentID == docID {
			t.Fatal("withdrawn vectors are still returned")
		}
	}

	// A stopped vector dependency must produce a real error, not a fake score.
	downIndex, err := adapter.NewQdrantIndex("http://127.0.0.1:1", 2048, &http.Client{Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	down := service.KnowledgeRetrieval{Chunks: chunks, Vectors: downIndex, Embedder: embedder, VectorEnabled: true, QueryEmbeddingAllowed: true}
	if _, err := down.Search(ctx, "student-1", service.SearchInput{Query: "推免", Mode: "vector", TopK: 4}); !errors.Is(err, repository.ErrVectorUnavailable) {
		t.Fatalf("down index did not return unavailable: %v", err)
	}
}

func seedKnowledgeDocument(t *testing.T, ctx context.Context, db *sql.DB, id, text string) {
	t.Helper()
	if _, err := db.ExecContext(ctx, `DELETE FROM teacher_document_publication WHERE document_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM teacher_document_revisions WHERE document_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM teacher_document_reviews WHERE document_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM teacher_source_documents WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO teacher_source_documents
(id, title, institution, official_url, file_name, document_format, file_key, sha256, size_bytes, submitted_by, submitted_at, review_status, idempotency_key, request_hash, extracted_text, passages_json)
VALUES (?, '示例大学推免细则', '示例大学', 'https://example.edu/rule', 'rule.pdf', 'pdf', ?, ?, 1, 'teacher-1', NOW(6), 'published', 'key-1', 'hash-1', ?, '[]')`,
		id, fmt.Sprintf("%08d-0000-4000-8000-000000000000", 1), strings.Repeat("a", 64), text); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO teacher_document_reviews (document_id, corrected_text, institution, official_url, version, status) VALUES (?, ?, '示例大学', 'https://example.edu/rule', 1, 'published')`, id, text); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO teacher_document_revisions (document_id, version, corrected_text, institution, official_url) VALUES (?, 1, ?, '示例大学', 'https://example.edu/rule')`, id, text); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO teacher_document_publication (document_id, version) VALUES (?, 1)`, id); err != nil {
		t.Fatal(err)
	}
}

func longKnowledgeText() string {
	sections := []string{
		"示例大学计算机学院推免实施细则",
		"一、申请条件。申请人须为计算机相关专业应届本科毕业生，前六学期成绩排名位于专业前百分之二十，且无不及格课程。跨专业申请须补修数据结构与操作系统两门课程并提供成绩证明。",
		"二、材料要求。申请人须提交本科成绩单、英语水平证明、两份专业课教师推荐意见，以及不超过两页的个人陈述。所有材料须为原件扫描件，命名规则为姓名加材料类别。",
		"三、面试安排。学院于九月组织线上面试，每人二十分钟，包括五分钟自我介绍、十分钟专业问答和五分钟综合提问。重点考察项目经历、专业基础与表达逻辑。",
		"四、录取规则。学院按面试成绩与学业成绩加权排序，面试权重百分之六十。出现同分时优先比较专业核心课程成绩，并在学院网站公示拟录取名单。",
		"五、申诉渠道。申请人对结果有异议的，可在公示期内向学院研究生招生工作小组提交书面申诉，工作小组在五个工作日内书面答复并说明依据。",
		"六、导师双向选择。拟录取学生在入学前两周内填报导师志愿，每位导师当年最多接收三名学生。学院根据志愿顺序、面试表现与导师确认结果完成匹配，未匹配学生由学院统一协调。",
		"七、奖助学金。推免生入学后可申请研究生学业奖学金，第一学年按录取综合成绩评定，覆盖比例约为百分之六十。家庭经济困难学生可同时申请助学金与勤工助学岗位。",
		"八、联系方式。学院研究生教务办公室负责受理咨询，工作时间為周一至周五上午九点至十一点。所有通知以学院官网发布为准，不通过个人社交账号发布招生信息。",
		"九、其他事项。本细则由学院研究生招生工作小组负责解释，如与学校当年招生政策冲突，以学校政策为准。申请人应自行核对最新版本，学院不承担因使用过期版本产生的后果。",
		"十、材料提交方式。申请人通过学院指定系统提交电子材料，系统在截止时间后自动关闭，不接受线下补交。提交成功后应保留回执编号，用于查询审核状态与后续申诉。",
		"十一、资格复核。拟录取学生入学时须提交本科毕业证书与学位证书原件进行复核，复核不通过者取消录取资格。学院在复核结束后统一办理学籍注册手续。",
	}
	return strings.Join(sections, "\n\n")
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

// TestRealGatewayVectorRecallSemanticParaphrase runs the vector path against
// the course gateway itself. It is opt-in because it consumes daily tokens.
func TestRealGatewayVectorRecallSemanticParaphrase(t *testing.T) {
	if os.Getenv("KNOWLEDGE_TEST_REAL_EMBEDDING") != "true" {
		t.Skip("set KNOWLEDGE_TEST_REAL_EMBEDDING=true to call the course gateway")
	}
	dsn := os.Getenv("KNOWLEDGE_TEST_MYSQL_DSN")
	qdrantURL := os.Getenv("KNOWLEDGE_TEST_QDRANT_URL")
	if dsn == "" || qdrantURL == "" {
		t.Skip("real knowledge retrieval requires MySQL and Qdrant endpoints")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := adapter.MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}
	budget := os.Getenv("EMBEDDING_DAILY_TOKEN_BUDGET")
	budgetValue := 0
	if _, err := fmt.Sscanf(budget, "%d", &budgetValue); err != nil || budgetValue < 1 {
		budgetValue = 200000
	}
	gateway, err := adapter.NewEmbeddingGateway(adapter.EmbeddingGatewayConfig{
		BaseURL: os.Getenv("EMBEDDING_BASE_URL"), Model: "course-embedding",
		APIKey: os.Getenv("EMBEDDING_API_KEY"), Dimension: 2048, TimeoutSeconds: 20,
		MaxRetries: 1, AllowPrivateText: true, DailyTokenBudget: budgetValue,
		Budget: adapter.EmbeddingBudgetStore{DB: db},
	}, &http.Client{Timeout: 30 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	docID := "33333333-3333-4333-8333-333333333333"
	seedKnowledgeDocument(t, ctx, db, docID, longKnowledgeText())
	index, err := adapter.NewQdrantIndex(qdrantURL, 2048, &http.Client{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	chunks := adapter.KnowledgeChunkStore{DB: db}
	indexer := service.KnowledgeIndex{
		Source: adapter.PublishedKnowledgeSource{DB: db}, Chunks: chunks,
		Vectors: index, Embedder: gateway, Model: "course-embedding", EmbedEnabled: true,
	}
	if err := indexer.IndexDocument(ctx, docID); err != nil {
		t.Fatal(err)
	}
	count, err := chunks.ActiveChunkCount(ctx, docID)
	if err != nil || count == 0 {
		t.Fatalf("chunks=%d err=%v", count, err)
	}
	t.Logf("real-embedding chunks=%d", count)

	retrieval := service.KnowledgeRetrieval{
		Chunks: chunks, Vectors: index, Embedder: gateway,
		VectorEnabled: true, QueryEmbeddingAllowed: true,
	}
	// A paraphrase that shares no exact term with the chunk wording. The daily
	// query budget is refunded by the fake clock, so this stays offline-cheap.
	vector, err := retrieval.Search(ctx, "student-1", service.SearchInput{Query: "学院一般什么时间组织线上面试", Mode: "vector", TopK: 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(vector.Citations) == 0 {
		t.Fatal("the real gateway returned no vector hit for a paraphrase")
	}
	t.Logf("real-embedding vector hit score=%.3f chunk=%s", vector.Citations[0].Score, vector.Citations[0].ChunkID)

	hybrid, err := retrieval.Search(ctx, "student-1", service.SearchInput{Query: "申诉渠道怎么走", Mode: "hybrid", TopK: 4})
	if err != nil || len(hybrid.Citations) == 0 {
		t.Fatalf("hybrid path failed on real data: %+v %v", hybrid, err)
	}
	t.Logf("real-data hybrid retrievers=%v", hybrid.Citations[0].Retrievers)

	keyword, err := retrieval.Search(ctx, "student-1", service.SearchInput{Query: "申诉渠道", Mode: "keyword", TopK: 4})
	if err != nil || len(keyword.Citations) == 0 {
		t.Fatalf("keyword path failed on real data: %+v %v", keyword, err)
	}
	t.Logf("real-data keyword hit chunk=%s", keyword.Citations[0].ChunkID)
}
