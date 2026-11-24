package adapter

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"group-platform/internal/repository"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Real isolated command test: the consumer runs in a separate OS process and
// receives work through the durable outbox and RabbitMQ queue.
func TestRealIndependentExtractionWorkerProcess(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" || os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn || os.Getenv("EXTRACTION_REAL_ISOLATED") != "1" || os.Getenv("EXTRACTION_REAL_PROCESS") != "1" {
		t.Skip("requires explicit isolated database, broker and worker-process acceptance")
	}
	binary := os.Getenv("EXTRACTION_WORKER_BINARY")
	workerUser := os.Getenv("EXTRACTION_WORKER_DB_USER")
	workerPassword := os.Getenv("EXTRACTION_WORKER_DB_PASSWORD")
	address := os.Getenv("EXTRACTION_REAL_AMQP_URL")
	fixture := os.Getenv("REAL_TEACHER_OCR_FIXTURE")
	ocr := os.Getenv("REAL_TEACHER_OCR_EXECUTABLE")
	expected := os.Getenv("REAL_TEACHER_OCR_EXPECTED")
	parent := os.Getenv("EXTRACTION_REAL_ORIGINAL_DIR")
	if binary == "" || workerUser == "" || workerPassword == "" || address == "" || fixture == "" || ocr == "" || expected == "" || !filepath.IsAbs(parent) {
		t.Fatal("missing explicit worker-process test configuration")
	}
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal("synthetic fixture unavailable")
	}
	// Keep the bound below the 90-second lease so recovery cannot mask a stuck delivery.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal("isolated database unavailable")
	}
	defer db.Close()
	if err = MigrateN3(ctx, db); err != nil {
		t.Fatal("isolated schema unavailable")
	}

	suffix := extractionToken()[:20]
	actor := "proc-" + suffix
	if _, err = db.ExecContext(ctx, `INSERT INTO synthetic_accounts(id,role,active) VALUES(?,'teacher',TRUE)`, actor); err != nil {
		t.Fatal("synthetic teacher setup failed")
	}
	root := filepath.Join(parent, "worker-process-"+suffix)
	if err = os.Mkdir(root, 0700); err != nil {
		t.Fatal("private test directory unavailable")
	}
	token := extractionToken()
	id := fmt.Sprintf("%s-%s-4%s-8%s-%s", token[:8], token[8:12], token[13:16], token[17:20], token[20:32])
	sum := sha256.Sum256(data)
	document := repository.TeacherOriginalReference{
		ID: id, TeacherID: actor, Title: "Synthetic independent worker",
		FileName: "synthetic.png", Format: "png", SizeBytes: int64(len(data)),
		SHA256: hex.EncodeToString(sum[:]), RequestHash: strings.Repeat("b", 64),
		IdempotencyKey: "worker-" + id, SubmittedAt: time.Now().UTC(),
	}
	if err = SaveTeacherOriginal(ctx, root, id, data); err != nil {
		t.Fatal("synthetic original could not be staged")
	}
	if _, err = (ExtractionStore{DB: db}).Enqueue(ctx, document); err != nil {
		t.Fatal("isolated task could not be queued")
	}

	queue := "course-worker-process-" + suffix
	cmd := exec.Command(binary)
	cmd.Env = []string{
		"APP_ENV=test", "MYSQL_HOST=127.0.0.1", "MYSQL_PORT=3306",
		"MYSQL_DATABASE=account_migration_test", "MYSQL_USER=" + workerUser,
		"MYSQL_PASSWORD=" + workerPassword, "EXTRACTION_AMQP_URL=" + address,
		"EXTRACTION_QUEUE=" + queue, "TEACHER_SOURCE_DIR=" + root,
		"TEACHER_OCR_EXECUTABLE=" + ocr,
	}
	var workerStdout, workerStderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &workerStdout, &workerStderr
	workerStarted := time.Now()
	if err = cmd.Start(); err != nil {
		t.Fatal("independent worker process did not start")
	}
	done := make(chan struct{})
	var processErr error
	go func() { processErr = cmd.Wait(); close(done) }()
	stopped := false
	defer func() {
		if stopped {
			return
		}
		_ = cmd.Process.Signal(os.Interrupt)
		select {
		case <-done:
			stopped = true
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-done
			stopped = true
		}
	}()

	deadline := time.NewTicker(200 * time.Millisecond)
	defer deadline.Stop()
	var observations []string
	lastObservation := ""
	for {
		var state string
		var attempts int
		var failureCode string
		if err = db.QueryRowContext(ctx, `SELECT state,attempts,failure_code FROM teacher_extraction_tasks WHERE id=?`, id).Scan(&state, &attempts, &failureCode); err != nil {
			t.Fatal("worker task state unavailable")
		}
		observation := fmt.Sprintf("state=%s attempts=%d failure=%s", state, attempts, failureCode)
		if observation != lastObservation {
			observations = append(observations, observation)
			lastObservation = observation
		}
		if state == "succeeded" {
			t.Logf("independent worker completed task in %s", time.Since(workerStarted).Round(time.Millisecond))
			t.Logf("independent worker task transitions: %s", strings.Join(observations, "; "))
			break
		}
		if state == "failed" {
			t.Fatal("independent worker reported task failure")
		}
		select {
		case <-done:
			stopped = true
			t.Fatalf("independent worker exited before completion (error=%v)", processErr)
		case <-ctx.Done():
			t.Fatal("independent worker completion timeout")
		case <-deadline.C:
		}
	}

	var count int
	var extracted, reviewStatus string
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*),MAX(extracted_text),MAX(review_status) FROM teacher_source_documents WHERE id=?`, id).Scan(&count, &extracted, &reviewStatus); err != nil || count != 1 || reviewStatus != "pending" || !strings.Contains(extracted, expected) {
		t.Fatal("independent worker result was missing, duplicated or not pending review")
	}
	var attempts int
	if err = db.QueryRowContext(ctx, `SELECT attempts FROM teacher_extraction_tasks WHERE id=?`, id).Scan(&attempts); err != nil || attempts != 1 {
		t.Fatal("independent worker required lease recovery or repeated claims")
	}
	if err = CheckTeacherOriginal(ctx, db, root, id); err != nil {
		t.Fatalf("independent worker original integrity check failed: %v", err)
	}
	_ = cmd.Process.Signal(os.Interrupt)
	select {
	case <-done:
		stopped = true
		if processErr != nil {
			t.Fatal("independent worker did not stop cleanly")
		}
		t.Logf("independent worker stdout: %q", workerStdout.String())
		t.Logf("independent worker stderr: %q", workerStderr.String())
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		stopped = true
		t.Fatal("independent worker did not stop promptly")
	}
}
