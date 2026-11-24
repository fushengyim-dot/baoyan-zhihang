package adapter

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"group-platform/internal/repository"
)

func TestRealExtractionMySQLTransactionalBoundaries(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" || os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn || os.Getenv("EXTRACTION_REAL_ISOLATED") != "1" {
		t.Skip("requires explicitly isolated MySQL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	admin, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal("isolated MySQL is unavailable")
	}
	defer admin.Close()

	suffix := extractionToken()[:16]
	sourceName := "extraction_restore_source_" + suffix
	targetName := "extraction_restore_target_" + suffix
	for _, name := range []string{sourceName, targetName} {
		if _, err = admin.ExecContext(ctx, "CREATE DATABASE "+name+" CHARACTER SET utf8mb4"); err != nil {
			t.Fatal("isolated migration database could not be created")
		}
	}
	source, err := sql.Open("mysql", fmt.Sprintf("root@tcp(127.0.0.1:3306)/%s?parseTime=true", sourceName))
	if err != nil {
		t.Fatal("isolated migration source is unavailable")
	}
	target, err := sql.Open("mysql", fmt.Sprintf("root@tcp(127.0.0.1:3306)/%s?parseTime=true", targetName))
	if err != nil {
		source.Close()
		t.Fatal("isolated migration target is unavailable")
	}
	defer func() {
		_ = source.Close()
		_ = target.Close()
		for _, name := range []string{sourceName, targetName} {
			_, _ = admin.ExecContext(context.Background(), "DROP DATABASE "+name)
		}
	}()

	if err = createExtractionSchemaAt006(ctx, source); err != nil {
		t.Fatal("synthetic schema 006 could not be created")
	}
	legacyTeacher := "legacy-" + suffix
	legacyDocument := extractionUUID()
	if _, err = source.ExecContext(ctx, "INSERT INTO synthetic_accounts(id,role,active) VALUES(?,'teacher',TRUE)", legacyTeacher); err != nil {
		t.Fatal("synthetic legacy teacher could not be created")
	}
	if _, err = source.ExecContext(ctx, `INSERT INTO teacher_source_documents (id,title,institution,official_url,file_name,document_format,file_key,sha256,size_bytes,page_count,submitted_by,submitted_at,review_status,idempotency_key,request_hash,extracted_text,passages_json) VALUES(?,?,?,?,?,?,?,?,?,1,?,UTC_TIMESTAMP(6),'published',?,?,?, '[]')`,
		legacyDocument, "Synthetic preserved document", "Synthetic University", "https://example.invalid", "synthetic.txt", "txt", legacyDocument, strings.Repeat("a", 64), 24, legacyTeacher, "legacy-"+suffix, strings.Repeat("b", 64), "synthetic original text"); err != nil {
		t.Fatal("synthetic legacy document could not be created")
	}
	if _, err = source.ExecContext(ctx, `INSERT INTO teacher_document_reviews(document_id,corrected_text,institution,official_url,version,status) VALUES(?,?,?,?,1,'published')`,
		legacyDocument, "synthetic reviewed text", "Synthetic University", "https://example.invalid"); err != nil {
		t.Fatal("synthetic legacy review could not be created")
	}
	if _, err = source.ExecContext(ctx, `INSERT INTO teacher_document_revisions(document_id,version,corrected_text,institution,official_url) VALUES(?,1,?,?,?)`,
		legacyDocument, "synthetic reviewed text", "Synthetic University", "https://example.invalid"); err != nil {
		t.Fatal("synthetic legacy revision could not be created")
	}
	if _, err = source.ExecContext(ctx, `INSERT INTO teacher_document_publication(document_id,version) VALUES(?,1)`, legacyDocument); err != nil {
		t.Fatal("synthetic legacy publication could not be created")
	}
	assertLegacyPreserved := func(db *sql.DB) {
		t.Helper()
		var original, digest, reviewed, revision string
		var reviewVersion, publicationVersion, teacherCount int
		if err := db.QueryRowContext(ctx, "SELECT extracted_text,sha256 FROM teacher_source_documents WHERE id=?", legacyDocument).Scan(&original, &digest); err != nil {
			t.Fatal("legacy document lookup failed")
		}
		if err := db.QueryRowContext(ctx, "SELECT corrected_text,version FROM teacher_document_reviews WHERE document_id=?", legacyDocument).Scan(&reviewed, &reviewVersion); err != nil {
			t.Fatal("legacy review lookup failed")
		}
		if err := db.QueryRowContext(ctx, "SELECT corrected_text FROM teacher_document_revisions WHERE document_id=? AND version=1", legacyDocument).Scan(&revision); err != nil {
			t.Fatal("legacy revision lookup failed")
		}
		if err := db.QueryRowContext(ctx, "SELECT version FROM teacher_document_publication WHERE document_id=?", legacyDocument).Scan(&publicationVersion); err != nil {
			t.Fatal("legacy publication lookup failed")
		}
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM synthetic_accounts WHERE id=?", legacyTeacher).Scan(&teacherCount); err != nil {
			t.Fatal("legacy teacher lookup failed")
		}
		if original != "synthetic original text" || digest != strings.Repeat("a", 64) || reviewed != "synthetic reviewed text" || revision != reviewed || reviewVersion != 1 || publicationVersion != 1 || teacherCount != 1 {
			t.Fatal("legacy teacher/document/review data changed")
		}
	}
	assertLegacyPreserved(source)

	var backup bytes.Buffer
	dump := exec.CommandContext(ctx, "mysqldump", "--protocol=TCP", "--host=127.0.0.1", "--port=3306", "--user=root", "--single-transaction", "--skip-lock-tables", sourceName)
	dump.Stdout = &backup
	dump.Stderr = &bytes.Buffer{}
	if err = dump.Run(); err != nil || backup.Len() == 0 || backup.Len() > 5<<20 {
		t.Fatal("isolated schema 006 backup failed or exceeded its size bound")
	}
	restore := exec.CommandContext(ctx, "mysql", "--protocol=TCP", "--host=127.0.0.1", "--port=3306", "--user=root", targetName)
	restore.Stdin = bytes.NewReader(backup.Bytes())
	restore.Stdout = &bytes.Buffer{}
	restore.Stderr = &bytes.Buffer{}
	if err = restore.Run(); err != nil {
		t.Fatal("isolated schema 006 restore failed")
	}
	if err = target.PingContext(ctx); err != nil {
		t.Fatal("restored database is unavailable")
	}
	assertLegacyPreserved(target)

	trigger := "fail_extraction_migration_" + suffix
	triggerSQL := fmt.Sprintf(`CREATE TRIGGER %s BEFORE INSERT ON schema_migrations FOR EACH ROW BEGIN IF NEW.version='007_teacher_extraction' THEN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='synthetic migration failure'; END IF; END`, trigger)
	if _, err = target.ExecContext(ctx, triggerSQL); err != nil {
		t.Fatal("synthetic migration failure trigger could not be installed")
	}
	if err = MigrateN3(ctx, target); err == nil {
		t.Fatal("migration succeeded despite the injected version-receipt failure")
	}
	if _, err = target.ExecContext(ctx, "DROP TRIGGER "+trigger); err != nil {
		t.Fatal("synthetic migration failure trigger could not be removed")
	}
	var receipts, tables int
	if err = target.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version='007_teacher_extraction'").Scan(&receipts); err != nil || receipts != 0 {
		t.Fatal("failed migration was incorrectly recorded as applied")
	}
	if err = MigrateN3(ctx, target); err != nil {
		t.Fatal("partially applied additive migration did not recover on retry")
	}
	if err = MigrateN3(ctx, target); err != nil {
		t.Fatal("repeated migration run failed")
	}
	if err = target.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version='007_teacher_extraction'").Scan(&receipts); err != nil || receipts != 1 {
		t.Fatal("migration version receipt is missing or duplicated")
	}
	if err = target.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name IN ('teacher_extraction_tasks','teacher_extraction_outbox')").Scan(&tables); err != nil || tables != 2 {
		t.Fatal("additive extraction tables are incomplete")
	}
	assertLegacyPreserved(target)

	teacherID := "worker-" + suffix
	if _, err = target.ExecContext(ctx, "INSERT INTO synthetic_accounts(id,role,active) VALUES(?,'teacher',TRUE)", teacherID); err != nil {
		t.Fatal("synthetic worker teacher could not be created")
	}
	store := ExtractionStore{DB: target}
	makeTask := func() repository.TeacherOriginalReference {
		id := extractionUUID()
		d := repository.TeacherOriginalReference{ID: id, TeacherID: teacherID, Title: "Synthetic extraction", Institution: "Synthetic University", OfficialURL: "https://example.invalid", FileName: "synthetic.docx", Format: "docx", SizeBytes: 42, SHA256: strings.Repeat("c", 64), RequestHash: strings.Repeat("d", 64), IdempotencyKey: "key-" + id, SubmittedAt: time.Now().UTC()}
		raw, marshalErr := json.Marshal(d)
		if marshalErr != nil {
			t.Fatal("synthetic extraction metadata could not be encoded")
		}
		if _, insertErr := target.ExecContext(ctx, `INSERT INTO teacher_extraction_tasks(id,teacher_id,idempotency_key,request_hash,metadata,state,attempts,retry_at) VALUES(?,?,?,?,?,'pending',0,UTC_TIMESTAMP(6))`, d.ID, d.TeacherID, d.IdempotencyKey, d.RequestHash, raw); insertErr != nil {
			t.Fatal("synthetic extraction task could not be created")
		}
		return d
	}
	readTask := func(id string) (string, int, string, string) {
		t.Helper()
		var state, token string
		var attempts int
		var failure string
		if err := target.QueryRowContext(ctx, "SELECT state,attempts,COALESCE(lease_token,''),failure_code FROM teacher_extraction_tasks WHERE id=?", id).Scan(&state, &attempts, &token, &failure); err != nil {
			t.Fatal("synthetic extraction task lookup failed")
		}
		return state, attempts, token, failure
	}

	completion := makeTask()
	completionLease, claimState, err := store.Claim(ctx, completion.ID)
	if err != nil || claimState != repository.ExtractionClaimed {
		t.Fatal("real MySQL task claim failed")
	}
	completionTrigger := "fail_extraction_complete_" + suffix
	completionTriggerSQL := fmt.Sprintf(`CREATE TRIGGER %s BEFORE UPDATE ON teacher_extraction_tasks FOR EACH ROW BEGIN IF OLD.id='%s' AND NEW.state='succeeded' THEN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='synthetic completion failure'; END IF; END`, completionTrigger, completion.ID)
	if _, err = target.ExecContext(ctx, completionTriggerSQL); err != nil {
		t.Fatal("synthetic completion failure trigger could not be installed")
	}
	output := repository.ExtractedDocument{Format: "docx", PageCount: 1, Text: "synthetic extracted review text"}
	if err = store.Complete(ctx, completionLease, output); err == nil {
		t.Fatal("completion committed despite the injected task-state failure")
	}
	if _, err = target.ExecContext(ctx, "DROP TRIGGER "+completionTrigger); err != nil {
		t.Fatal("synthetic completion failure trigger could not be removed")
	}
	state, attempts, leaseToken, _ := readTask(completion.ID)
	var documentCount int
	if err = target.QueryRowContext(ctx, "SELECT COUNT(*) FROM teacher_source_documents WHERE id=?", completion.ID).Scan(&documentCount); err != nil || state != "processing" || attempts != 1 || leaseToken != completionLease.Token || documentCount != 0 {
		t.Fatal("completion transaction left partial task or document state")
	}
	if err = store.Complete(ctx, completionLease, output); err != nil {
		t.Fatal("completion transaction could not succeed after removing the injected failure")
	}
	state, attempts, leaseToken, _ = readTask(completion.ID)
	if err = target.QueryRowContext(ctx, "SELECT COUNT(*) FROM teacher_source_documents WHERE id=? AND review_status='pending'", completion.ID).Scan(&documentCount); err != nil || state != "succeeded" || attempts != 1 || leaseToken != "" || documentCount != 1 {
		t.Fatal("successful completion did not persist exactly one pending-review document and terminal task")
	}

	retry := makeTask()
	retryLease, claimState, err := store.Claim(ctx, retry.ID)
	if err != nil || claimState != repository.ExtractionClaimed {
		t.Fatal("retry task claim failed")
	}
	outboxTrigger := "fail_extraction_outbox_" + suffix
	outboxTriggerSQL := fmt.Sprintf(`CREATE TRIGGER %s BEFORE INSERT ON teacher_extraction_outbox FOR EACH ROW BEGIN IF NEW.task_id='%s' THEN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='synthetic outbox failure'; END IF; END`, outboxTrigger, retry.ID)
	if _, err = target.ExecContext(ctx, outboxTriggerSQL); err != nil {
		t.Fatal("synthetic outbox failure trigger could not be installed")
	}
	if err = store.Fail(ctx, retryLease, "extraction_failed", true); err == nil {
		t.Fatal("retry transaction succeeded despite the injected outbox failure")
	}
	if _, err = target.ExecContext(ctx, "DROP TRIGGER "+outboxTrigger); err != nil {
		t.Fatal("synthetic outbox failure trigger could not be removed")
	}
	state, attempts, leaseToken, failure := readTask(retry.ID)
	if state != "processing" || attempts != 1 || leaseToken != retryLease.Token || failure != "" {
		t.Fatal("retry transaction did not roll back the task update")
	}
	var outboxCount int
	if err = target.QueryRowContext(ctx, "SELECT COUNT(*) FROM teacher_extraction_outbox WHERE task_id=?", retry.ID).Scan(&outboxCount); err != nil || outboxCount != 0 {
		t.Fatal("failed retry transaction left an outbox row")
	}
	if err = store.Fail(ctx, retryLease, "extraction_failed", true); err != nil {
		t.Fatal("retry transaction failed after removing the injected failure")
	}
	state, attempts, leaseToken, failure = readTask(retry.ID)
	var generation int
	if err = target.QueryRowContext(ctx, "SELECT generation FROM teacher_extraction_outbox WHERE task_id=?", retry.ID).Scan(&generation); err != nil || state != "pending" || attempts != 1 || leaseToken != "" || failure != "extraction_failed" || generation != 1 {
		t.Fatal("retry transaction did not persist the task and outbox together")
	}

	permanent := makeTask()
	permanentLease, claimState, err := store.Claim(ctx, permanent.ID)
	if err != nil || claimState != repository.ExtractionClaimed {
		t.Fatal("permanent-failure task claim failed")
	}
	if err = store.Fail(ctx, permanentLease, "invalid_extraction", false); err != nil {
		t.Fatal("permanent failure could not be stored")
	}
	state, attempts, leaseToken, failure = readTask(permanent.ID)
	if err = target.QueryRowContext(ctx, "SELECT COUNT(*) FROM teacher_extraction_outbox WHERE task_id=?", permanent.ID).Scan(&outboxCount); err != nil || state != "failed" || attempts != 1 || leaseToken != "" || failure != "invalid_extraction" || outboxCount != 0 {
		t.Fatal("permanent failure incorrectly scheduled retry or retained its lease")
	}

	expired := makeTask()
	oldToken := strings.Repeat("e", 64)
	if _, err = target.ExecContext(ctx, `UPDATE teacher_extraction_tasks SET state='processing',attempts=1,lease_token=?,lease_until=DATE_SUB(UTC_TIMESTAMP(6),INTERVAL 1 SECOND),retry_at=DATE_SUB(UTC_TIMESTAMP(6),INTERVAL 1 SECOND) WHERE id=?`, oldToken, expired.ID); err != nil {
		t.Fatal("expired lease fixture could not be prepared")
	}
	const workers = 8
	start := make(chan struct{})
	type claimResult struct {
		lease repository.ExtractionLease
		state repository.ExtractionClaimState
		err   error
	}
	results := make(chan claimResult, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			lease, state, claimErr := store.Claim(ctx, expired.ID)
			results <- claimResult{lease: lease, state: state, err: claimErr}
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	claimed := 0
	var winningToken string
	for result := range results {
		if result.err != nil {
			t.Fatal("concurrent MySQL claim failed")
		}
		switch result.state {
		case repository.ExtractionClaimed:
			claimed++
			winningToken = result.lease.Token
		case repository.ExtractionBusy:
		default:
			t.Fatalf("unexpected concurrent claim state %v", result.state)
		}
	}
	state, attempts, leaseToken, _ = readTask(expired.ID)
	if claimed != 1 || len(winningToken) != 64 || winningToken == oldToken || leaseToken != winningToken || state != "processing" || attempts != 2 {
		t.Fatal("expired lease was not replaced exactly once under concurrent claim")
	}
}

func createExtractionSchemaAt006(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE schema_migrations(version VARCHAR(32) PRIMARY KEY,applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		return err
	}
	for _, version := range []string{"001_n3_location", "002_local_account_auth", "004_teacher_source_documents", "005_teacher_document_reviews", "006_teacher_document_revisions"} {
		script, err := n3Migrations.ReadFile("migrations/" + version + ".sql")
		if err != nil {
			return err
		}
		for _, statement := range strings.Split(string(script), ";") {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			if _, err = db.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
		if _, err = db.ExecContext(ctx, "INSERT INTO schema_migrations(version) VALUES(?)", version); err != nil {
			return err
		}
	}
	return nil
}

func extractionUUID() string {
	token := extractionToken()
	return fmt.Sprintf("%s-%s-4%s-8%s-%s", token[:8], token[8:12], token[13:16], token[17:20], token[20:32])
}
