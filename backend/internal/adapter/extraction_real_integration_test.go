package adapter

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// This is deliberately opt-in. A skipped test is not real database/broker acceptance.
func TestRealExtractionMySQLRabbitOCR(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" || os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn || os.Getenv("EXTRACTION_REAL_ISOLATED") != "1" {
		t.Skip("requires dedicated MySQL/RabbitMQ and real synthetic OCR fixture")
	}
	address := os.Getenv("EXTRACTION_REAL_AMQP_URL")
	fixture := os.Getenv("REAL_TEACHER_OCR_FIXTURE")
	executable := os.Getenv("REAL_TEACHER_OCR_EXECUTABLE")
	expected := os.Getenv("REAL_TEACHER_OCR_EXPECTED")
	if address == "" || fixture == "" || executable == "" || expected == "" {
		t.Fatal("missing explicit real test configuration")
	}
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal("synthetic fixture unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal("isolated database unavailable")
	}
	defer db.Close()
	if err = MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err = MigrateN3(ctx, db); err != nil {
		t.Fatal("migration retry failed")
	}
	suffix := extractionToken()[:20]
	actor := "test-" + suffix
	if _, err = db.ExecContext(ctx, `INSERT INTO synthetic_accounts(id,role,active) VALUES(?,'teacher',TRUE)`, actor); err != nil {
		t.Fatal("synthetic account insert failed")
	}
	parent := os.Getenv("EXTRACTION_REAL_ORIGINAL_DIR")
	if !filepath.IsAbs(parent) {
		t.Fatal("explicit private original directory required")
	}
	root := filepath.Join(parent, "extraction-"+suffix)
	if err = os.Mkdir(root, 0700); err != nil {
		t.Fatal("private test directory unavailable")
	}
	store := ExtractionStore{DB: db}
	var cleanupTaskIDs []string
	defer func() {
		for _, id := range cleanupTaskIDs {
			_, _ = db.ExecContext(context.Background(), `DELETE FROM teacher_extraction_outbox WHERE task_id=?`, id)
		}
	}()
	sum := sha256.Sum256(data)
	makeTask := func() repository.TeacherOriginalReference {
		token := extractionToken()
		id := fmt.Sprintf("%s-%s-4%s-8%s-%s", token[:8], token[8:12], token[13:16], token[17:20], token[20:32])
		d := repository.TeacherOriginalReference{ID: id, TeacherID: actor, Title: "Synthetic OCR", FileName: "synthetic.png", Format: "png", SizeBytes: int64(len(data)), SHA256: hex.EncodeToString(sum[:]), RequestHash: strings.Repeat("a", 64), IdempotencyKey: "key-" + id, SubmittedAt: time.Now().UTC()}
		if err := SaveTeacherOriginal(ctx, root, id, data); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Enqueue(ctx, d); err != nil {
			t.Fatal(err)
		}
		cleanupTaskIDs = append(cleanupTaskIDs, d.ID)
		return d
	}
	d := makeTask()
	// Same actor/key returns one persisted task even with simultaneous submissions.
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, e := store.Enqueue(ctx, d)
			if e == nil && id != d.ID {
				e = fmt.Errorf("idempotency changed id")
			}
			errs <- e
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	queue := "course-extraction-test-" + suffix
	broker, err := OpenExtractionRabbit(ctx, address, queue)
	if err != nil {
		t.Fatal(err)
	}
	defer broker.Close()
	worker := service.ExtractionWorker{Store: store, Originals: TeacherExtractionOriginalReader{Root: root}, Extractor: TeacherDocuments{OCR: TesseractTeacherOCR{Executable: executable, TempDir: root, ScaleDivisor: 1}}}
	consumeCtx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	var deliveries atomic.Int32
	go func() {
		done <- broker.Consume(consumeCtx, func(c context.Context, b []byte) (repository.ExtractionDisposition, error) {
			result, e := worker.Handle(c, b)
			if e == nil && result == repository.ExtractionAcknowledge {
				deliveries.Add(1)
			}
			return result, e
		})
	}()
	defer func() { stop(); broker.Close(); <-done }()
	// Direct explicit-ID publication avoids touching unrelated outbox rows in retained fixtures.
	body, _ := json.Marshal(map[string]any{"version": 1, "task_id": d.ID})
	if err = broker.Publish(ctx, body); err != nil {
		t.Fatal(err)
	}
	if err = broker.Publish(ctx, body); err != nil {
		t.Fatal(err)
	}
	for {
		var state string
		if err = db.QueryRowContext(ctx, `SELECT state FROM teacher_extraction_tasks WHERE id=?`, d.ID).Scan(&state); err != nil {
			t.Fatal(err)
		}
		if state == "succeeded" && deliveries.Load() >= 2 {
			break
		}
		if state == "failed" {
			t.Fatal("real extraction failed")
		}
		select {
		case <-ctx.Done():
			t.Fatal("worker completion timeout")
		case <-time.After(100 * time.Millisecond):
		}
	}
	var count int
	var text, status string
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_source_documents WHERE id=?`, d.ID).Scan(&count); err != nil || count != 1 {
		t.Fatal("duplicate result")
	}
	if err = db.QueryRowContext(ctx, `SELECT extracted_text,review_status FROM teacher_source_documents WHERE id=?`, d.ID).Scan(&text, &status); err != nil || status != "pending" || !strings.Contains(text, expected) {
		t.Fatal("real OCR/pending-review mismatch")
	}
	if err = CheckTeacherOriginal(ctx, db, root, d.ID); err != nil {
		t.Fatal(err)
	}
	// A newer lease rejects stale completion, including rollback of the result insert.
	d2 := makeTask()
	old, st, err := store.Claim(ctx, d2.ID)
	if err != nil || st != repository.ExtractionClaimed {
		t.Fatal("claim failed")
	}
	if _, err = db.ExecContext(ctx, `UPDATE teacher_extraction_tasks SET lease_until=DATE_SUB(UTC_TIMESTAMP(6),INTERVAL 1 SECOND) WHERE id=?`, d2.ID); err != nil {
		t.Fatal("expire isolated lease failed")
	}
	fresh, st, err := store.Claim(ctx, d2.ID)
	if err != nil || st != repository.ExtractionClaimed || fresh.Token == old.Token {
		t.Fatal("lease takeover failed")
	}
	output := repository.ExtractedDocument{Format: "png", PageCount: 1, Text: "synthetic fenced result"}
	if store.Complete(ctx, old, output) == nil {
		t.Fatal("stale completion accepted")
	}
	if _, err = db.ExecContext(ctx, `UPDATE synthetic_accounts SET active=FALSE WHERE id=?`, actor); err != nil {
		t.Fatal("revoke failed")
	}
	if store.Complete(ctx, fresh, output) == nil {
		t.Fatal("revoked completion accepted")
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_source_documents WHERE id=?`, d2.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("failed completion leaked result")
	}
}
