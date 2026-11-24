package adapter

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"group-platform/internal/repository"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestRealIndependentExtractionWorkerCrashRecovery proves that a process death
// after lease acquisition leaves the broker delivery and original recoverable.
// The replacement is the real worker binary and performs real Tesseract OCR.
func TestRealIndependentExtractionWorkerCrashRecovery(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" ||
		os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn ||
		os.Getenv("EXTRACTION_REAL_ISOLATED") != "1" ||
		os.Getenv("EXTRACTION_REAL_CRASH_RECOVERY") != "1" {
		t.Skip("requires explicit isolated MySQL, RabbitMQ and crash-recovery acceptance")
	}
	workerBinary := os.Getenv("EXTRACTION_WORKER_BINARY")
	workerUser := os.Getenv("EXTRACTION_WORKER_DB_USER")
	workerPassword := os.Getenv("EXTRACTION_WORKER_DB_PASSWORD")
	address := os.Getenv("EXTRACTION_REAL_AMQP_URL")
	fixture := os.Getenv("REAL_TEACHER_OCR_FIXTURE")
	ocr := os.Getenv("REAL_TEACHER_OCR_EXECUTABLE")
	expected := os.Getenv("REAL_TEACHER_OCR_EXPECTED")
	parent := os.Getenv("EXTRACTION_REAL_ORIGINAL_DIR")
	if workerBinary == "" || workerUser == "" || workerPassword == "" || address == "" ||
		fixture == "" || ocr == "" || expected == "" || !filepath.IsAbs(parent) {
		t.Fatal("missing explicit crash-recovery test configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal("isolated database unavailable")
	}
	defer db.Close()
	if err = MigrateN3(ctx, db); err != nil {
		t.Fatal("isolated schema unavailable")
	}
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal("synthetic OCR fixture unavailable")
	}
	suffix := extractionToken()[:20]
	teacherID := "crash-" + suffix
	if _, err = db.ExecContext(ctx, `INSERT INTO synthetic_accounts(id,role,active) VALUES(?,'teacher',TRUE)`, teacherID); err != nil {
		t.Fatal("synthetic teacher setup failed")
	}
	root := filepath.Join(parent, "worker-crash-"+suffix)
	if err = os.Mkdir(root, 0700); err != nil {
		t.Fatal("private original directory unavailable")
	}
	defer os.RemoveAll(root)
	id := extractionUUID()
	sum := sha256.Sum256(data)
	document := repository.TeacherOriginalReference{
		ID: id, TeacherID: teacherID, Title: "Synthetic crash recovery",
		FileName: "synthetic.png", Format: "png", SizeBytes: int64(len(data)),
		SHA256: hex.EncodeToString(sum[:]), RequestHash: strings.Repeat("c", 64),
		IdempotencyKey: "crash-" + id, SubmittedAt: time.Now().UTC(),
	}
	if err = SaveTeacherOriginal(ctx, root, id, data); err != nil {
		t.Fatal("synthetic original could not be staged")
	}
	store := ExtractionStore{DB: db}
	if _, err = store.Enqueue(ctx, document); err != nil {
		t.Fatal("isolated task could not be queued")
	}
	queue := "course-worker-crash-" + suffix
	publisher, err := OpenExtractionRabbit(ctx, address, queue)
	if err != nil {
		t.Fatal("isolated RabbitMQ publisher unavailable")
	}
	message, marshalErr := json.Marshal(struct {
		Version int    `json:"version"`
		TaskID  string `json:"task_id"`
	}{Version: 1, TaskID: id})
	if marshalErr != nil {
		publisher.Close()
		t.Fatal("synthetic task message could not be encoded")
	}
	if err = publisher.Publish(ctx, message); err != nil {
		publisher.Close()
		t.Fatal("synthetic persistent delivery was not confirmed")
	}
	publisher.Close()
	// This test publishes its own exact task delivery so older unrelated outbox
	// rows from neighboring acceptance cases cannot be consumed here.
	result, err := db.ExecContext(ctx, `UPDATE teacher_extraction_outbox SET dispatched_at=UTC_TIMESTAMP(6),relay_token=NULL,relay_until=NULL WHERE task_id=?`, id)
	if err != nil {
		t.Fatal("crash-recovery outbox state could not be finalized")
	}
	changed, err := result.RowsAffected()
	if err != nil || changed != 1 {
		t.Fatal("crash-recovery outbox row was not isolated")
	}

	// A separate test process consumes the actual durable message, commits a
	// processing lease, then is killed before it can settle the delivery.
	helper := exec.Command(os.Args[0], "-test.run=^TestExtractionCrashLeaseHolder$")
	helper.Env = []string{
		"EXTRACTION_CRASH_HOLD=1",
		"EXTRACTION_CRASH_TASK_ID=" + id,
		"EXTRACTION_REAL_AMQP_URL=" + address,
		"EXTRACTION_QUEUE=" + queue,
		"ACCOUNT_MIGRATION_TEST_DSN=" + dsn,
	}
	stdout, err := helper.StdoutPipe()
	if err != nil {
		t.Fatal("crash helper output pipe unavailable")
	}
	var helperStderr bytes.Buffer
	helper.Stderr = &helperStderr
	if err = helper.Start(); err != nil {
		t.Fatal("crash helper process did not start")
	}
	helperDone := make(chan error, 1)
	go func() { helperDone <- helper.Wait() }()
	claimLine := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "CRASH_LEASE_CLAIMED ") {
				claimLine <- line
				return
			}
		}
		claimLine <- ""
	}()
	select {
	case line := <-claimLine:
		if line == "" {
			_ = helper.Process.Kill()
			<-helperDone
			t.Fatal("crash helper did not claim the broker delivery")
		}
	case <-helperDone:
		t.Fatal("crash helper exited before acquiring the task lease")
	case <-ctx.Done():
		_ = helper.Process.Kill()
		<-helperDone
		t.Fatal("crash helper lease acquisition timed out")
	}
	var state, leaseToken string
	var attempts int
	if err = db.QueryRowContext(ctx, `SELECT state,attempts,COALESCE(lease_token,'') FROM teacher_extraction_tasks WHERE id=?`, id).Scan(&state, &attempts, &leaseToken); err != nil || state != "processing" || attempts != 1 || leaseToken == "" {
		_ = helper.Process.Kill()
		<-helperDone
		t.Fatal("crash helper did not persist exactly one active lease")
	}
	if err = helper.Process.Kill(); err != nil {
		<-helperDone
		t.Fatal("crash helper could not be terminated")
	}
	<-helperDone

	// Advance only this synthetic row's lease to the already-expired state.
	// This avoids a 90-second sleep without changing production lease semantics.
	result, err = db.ExecContext(ctx, `UPDATE teacher_extraction_tasks SET lease_until=DATE_SUB(UTC_TIMESTAMP(6),INTERVAL 1 SECOND),retry_at=DATE_SUB(UTC_TIMESTAMP(6),INTERVAL 1 SECOND) WHERE id=? AND state='processing' AND lease_token=?`, id, leaseToken)
	if err != nil {
		t.Fatal("synthetic lease could not be expired")
	}
	changed, err = result.RowsAffected()
	if err != nil || changed != 1 {
		t.Fatal("only the crashed test task lease may be expired")
	}

	replacement := exec.Command(workerBinary)
	replacement.Env = []string{
		"APP_ENV=test", "MYSQL_HOST=127.0.0.1", "MYSQL_PORT=3306",
		"MYSQL_DATABASE=account_migration_test", "MYSQL_USER=" + workerUser,
		"MYSQL_PASSWORD=" + workerPassword, "EXTRACTION_AMQP_URL=" + address,
		"EXTRACTION_QUEUE=" + queue, "TEACHER_SOURCE_DIR=" + root,
		"TEACHER_OCR_EXECUTABLE=" + ocr,
	}
	var replacementStdout, replacementStderr bytes.Buffer
	replacement.Stdout, replacement.Stderr = &replacementStdout, &replacementStderr
	started := time.Now()
	if err = replacement.Start(); err != nil {
		t.Fatal("replacement worker process did not start")
	}
	workerDone := make(chan error, 1)
	go func() { workerDone <- replacement.Wait() }()
	stopped := false
	defer func() {
		if stopped {
			return
		}
		_ = replacement.Process.Signal(os.Interrupt)
		select {
		case <-workerDone:
		case <-time.After(5 * time.Second):
			_ = replacement.Process.Kill()
			<-workerDone
		}
	}()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		var failure string
		if err = db.QueryRowContext(ctx, `SELECT state,attempts,failure_code FROM teacher_extraction_tasks WHERE id=?`, id).Scan(&state, &attempts, &failure); err != nil {
			t.Fatal("recovered task state unavailable")
		}
		if state == "succeeded" {
			break
		}
		if state == "failed" {
			t.Fatalf("recovered task entered terminal failure: %s", failure)
		}
		select {
		case processErr := <-workerDone:
			stopped = true
			t.Fatalf("replacement worker exited before recovery (error=%v)", processErr)
		case <-ctx.Done():
			t.Fatal("replacement worker did not recover the crashed task")
		case <-ticker.C:
		}
	}
	var count int
	var extracted, reviewStatus string
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*),MAX(extracted_text),MAX(review_status) FROM teacher_source_documents WHERE id=?`, id).Scan(&count, &extracted, &reviewStatus); err != nil || count != 1 || reviewStatus != "pending" || !strings.Contains(extracted, expected) {
		t.Fatal("crash recovery did not create exactly one real OCR review result")
	}
	if attempts != 2 {
		t.Fatalf("expected one crashed claim and one recovery claim, got %d attempts", attempts)
	}
	if err = CheckTeacherOriginal(ctx, db, root, id); err != nil {
		t.Fatalf("original integrity check failed after process crash: %v", err)
	}
	t.Logf("real worker recovered the task after a process crash in %s; lease attempts=%d; one pending review result persisted", time.Since(started).Round(time.Millisecond), attempts)
	_ = replacement.Process.Signal(os.Interrupt)
	select {
	case processErr := <-workerDone:
		stopped = true
		if processErr != nil {
			t.Fatal("replacement worker did not stop cleanly")
		}
	case <-time.After(5 * time.Second):
		_ = replacement.Process.Kill()
		<-workerDone
		stopped = true
		t.Fatal("replacement worker did not stop promptly")
	}
}

// TestExtractionCrashLeaseHolder is started only by the real isolated test
// above. It holds an unacknowledged RabbitMQ delivery after persisting a lease.
func TestExtractionCrashLeaseHolder(t *testing.T) {
	if os.Getenv("EXTRACTION_CRASH_HOLD") != "1" {
		return
	}
	ctx := context.Background()
	db, err := sql.Open("mysql", os.Getenv("ACCOUNT_MIGRATION_TEST_DSN"))
	if err != nil {
		t.Fatal("isolated database unavailable")
	}
	defer db.Close()
	broker, err := OpenExtractionRabbit(ctx, os.Getenv("EXTRACTION_REAL_AMQP_URL"), os.Getenv("EXTRACTION_QUEUE"))
	if err != nil {
		t.Fatal("isolated RabbitMQ unavailable")
	}
	store := ExtractionStore{DB: db}
	taskID := os.Getenv("EXTRACTION_CRASH_TASK_ID")
	err = broker.Consume(ctx, func(ctx context.Context, body []byte) (repository.ExtractionDisposition, error) {
		var message struct {
			Version int    `json:"version"`
			TaskID  string `json:"task_id"`
		}
		if err := json.Unmarshal(body, &message); err != nil || message.Version != 1 || message.TaskID != taskID {
			return repository.ExtractionReject, fmt.Errorf("unexpected synthetic delivery")
		}
		lease, state, err := store.Claim(ctx, taskID)
		if err != nil || state != repository.ExtractionClaimed || lease.Token == "" {
			return repository.ExtractionDeferred, fmt.Errorf("synthetic task was not claimed")
		}
		_, _ = fmt.Fprintln(os.Stdout, "CRASH_LEASE_CLAIMED "+lease.Token)
		select {}
	})
	if err == nil {
		t.Fatal("crash holder unexpectedly ended its delivery session")
	}
}
