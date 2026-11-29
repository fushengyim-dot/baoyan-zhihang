package adapter

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"group-platform/internal/handler"
	"group-platform/internal/service"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRealAsyncHTTPUnknownCommitRecovery(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" ||
		os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn ||
		os.Getenv("EXTRACTION_REAL_ISOLATED") != "1" {
		t.Skip("requires explicitly isolated MySQL for asynchronous commit recovery")
	}
	parent := os.Getenv("EXTRACTION_REAL_ORIGINAL_DIR")
	if !filepath.IsAbs(parent) {
		t.Fatal("private synthetic original directory required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal("isolated MySQL unavailable")
	}
	defer db.Close()
	if err = MigrateN3(ctx, db); err != nil {
		t.Fatal("isolated schema unavailable")
	}
	suffix := extractionToken()[:16]
	root := filepath.Join(parent, "async-unknown-commit-"+suffix)
	if err = os.Mkdir(root, 0700); err != nil {
		t.Fatal("private synthetic original directory unavailable")
	}
	defer os.RemoveAll(root)
	accounts := service.Accounts{Store: &AccountStore{DB: db}}
	username, password := "unknown"+suffix, "synthetic-only-"+suffix
	if err = accounts.AdminCreateTeacher(ctx, username, password); err != nil {
		t.Fatal("synthetic teacher setup failed")
	}
	actor, err := accounts.Authenticate(ctx, username, password)
	if err != nil {
		t.Fatal("synthetic teacher authentication failed")
	}
	token := "synthetic-session-" + suffix
	if err = accounts.CreateSession(ctx, actor.ID, token, ""); err != nil {
		t.Fatal("synthetic session setup failed")
	}
	const base = "/api/v1/teacher-information/extraction-tasks"
	original := []byte("%PDF-1.7\nSynthetic commit uncertainty fixture; no OCR is run by this intake test.")
	makeHandler := func(store ExtractionStore) http.Handler {
		upload := service.TeacherAsyncUpload{
			Files:     TeacherOriginalStager{Root: root},
			Originals: TeacherExtractionOriginalReader{Root: root},
			Store:     store,
		}
		return handler.WithTeacherAsyncUpload(http.NotFoundHandler(), true, accounts, upload)
	}
	request := func(app http.Handler, method, path, key string) *httptest.ResponseRecorder {
		var body bytes.Buffer
		if method == http.MethodPost {
			writer := multipart.NewWriter(&body)
			_ = writer.WriteField("title", "Synthetic commit outcome")
			file, createErr := writer.CreateFormFile("file", "synthetic.pdf")
			if createErr != nil {
				t.Fatal("synthetic multipart file unavailable")
			}
			if _, writeErr := file.Write(original); writeErr != nil {
				t.Fatal("synthetic PDF could not be written")
			}
			if closeErr := writer.Close(); closeErr != nil {
				t.Fatal("synthetic multipart form could not be closed")
			}
		}
		r := httptest.NewRequest(method, path, &body).WithContext(ctx)
		r.AddCookie(&http.Cookie{Name: "n3_session", Value: token})
		r.Header.Set("Idempotency-Key", key)
		if method == http.MethodPost {
			r.Header.Set("Content-Type", "multipart/form-data; boundary="+multipartBoundary(body.Bytes()))
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}
	// Recover the multipart boundary generated with the body. The form has one
	// part; parsing the first line avoids depending on a fixed test boundary.
	beforeCommitKey := "before-commit-" + suffix
	address, fired := commitFaultProxy(t, false)
	beforeDB, err := sql.Open("mysql", fmt.Sprintf("root@tcp(%s)/account_migration_test?parseTime=true&timeout=3s&readTimeout=5s&writeTimeout=5s", address))
	if err != nil {
		t.Fatal("before-commit fault connection unavailable")
	}
	before := request(makeHandler(ExtractionStore{DB: beforeDB}), http.MethodPost, base, beforeCommitKey)
	_ = beforeDB.Close()
	if !fired.Load() || before.Code != http.StatusServiceUnavailable {
		t.Fatalf("COMMIT request loss fired=%t status=%d, want 503", fired.Load(), before.Code)
	}
	assertSyntheticOriginals(t, root, original, 1)
	var taskCount, outboxCount int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?`, actor.ID, beforeCommitKey).Scan(&taskCount); err != nil || taskCount != 0 {
		t.Fatal("dropped COMMIT request unexpectedly created a task")
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_extraction_outbox WHERE task_id IN (SELECT id FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?)`, actor.ID, beforeCommitKey).Scan(&outboxCount); err != nil || outboxCount != 0 {
		t.Fatal("dropped COMMIT request unexpectedly created an outbox row")
	}

	// Retrying the same idempotency key may stage a second immutable original,
	// but it must create exactly one durable task and one outbox record.
	app := makeHandler(ExtractionStore{DB: db})
	retry := request(app, http.MethodPost, base, beforeCommitKey)
	var firstResult struct {
		Data service.ExtractionTaskResult `json:"data"`
	}
	if retry.Code != http.StatusAccepted || json.Unmarshal(retry.Body.Bytes(), &firstResult) != nil || firstResult.Data.ID == "" {
		t.Fatalf("retry after pre-commit loss status=%d", retry.Code)
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?`, actor.ID, beforeCommitKey).Scan(&taskCount); err != nil || taskCount != 1 {
		t.Fatal("retry after pre-commit loss did not create exactly one task")
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_extraction_outbox WHERE task_id=?`, firstResult.Data.ID).Scan(&outboxCount); err != nil || outboxCount != 1 {
		t.Fatal("retry after pre-commit loss did not create exactly one outbox row")
	}
	if err = CheckTeacherOriginal(ctx, db, root, firstResult.Data.ID); err != nil {
		t.Fatal("recovered task original failed integrity check")
	}
	assertSyntheticOriginals(t, root, original, 2)

	// This proxy forwards COMMIT to MySQL but drops its response. The API must
	// find the committed idempotency record and return that same task.
	afterCommitKey := "after-commit-" + suffix
	address, fired = commitFaultProxy(t, true)
	afterDB, err := sql.Open("mysql", fmt.Sprintf("root@tcp(%s)/account_migration_test?parseTime=true&timeout=3s&readTimeout=5s&writeTimeout=5s", address))
	if err != nil {
		t.Fatal("after-commit fault connection unavailable")
	}
	after := request(makeHandler(ExtractionStore{DB: afterDB}), http.MethodPost, base, afterCommitKey)
	_ = afterDB.Close()
	if !fired.Load() || after.Code != http.StatusAccepted {
		t.Fatalf("COMMIT response loss fired=%t status=%d, want recovered 202", fired.Load(), after.Code)
	}
	var committed struct {
		Data service.ExtractionTaskResult `json:"data"`
	}
	if err = json.Unmarshal(after.Body.Bytes(), &committed); err != nil || committed.Data.ID == "" || committed.Data.Status != "pending" {
		t.Fatal("unknown commit response did not return the committed pending task")
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?`, actor.ID, afterCommitKey).Scan(&taskCount); err != nil || taskCount != 1 {
		t.Fatal("commit response loss created duplicate or missing tasks")
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_extraction_outbox WHERE task_id=?`, committed.Data.ID).Scan(&outboxCount); err != nil || outboxCount != 1 {
		t.Fatal("commit response loss created duplicate or missing outbox")
	}
	if err = CheckTeacherOriginal(ctx, db, root, committed.Data.ID); err != nil {
		t.Fatal("committed task original failed integrity check")
	}
	replay := request(app, http.MethodPost, base, afterCommitKey)
	var replayed struct {
		Data service.ExtractionTaskResult `json:"data"`
	}
	if replay.Code != http.StatusAccepted || json.Unmarshal(replay.Body.Bytes(), &replayed) != nil || replayed.Data.ID != committed.Data.ID {
		t.Fatal("idempotent replay after lost COMMIT response did not return the same task")
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?`, actor.ID, afterCommitKey).Scan(&taskCount); err != nil || taskCount != 1 {
		t.Fatal("idempotent replay created a duplicate task")
	}
	status := request(app, http.MethodGet, base+"/"+committed.Data.ID, "")
	var statusResult struct {
		Data service.ExtractionTaskResult `json:"data"`
	}
	if status.Code != http.StatusOK || json.Unmarshal(status.Body.Bytes(), &statusResult) != nil || statusResult.Data.ID != committed.Data.ID {
		t.Fatal("durable task status could not be read after uncertain commit")
	}
	assertSyntheticOriginals(t, root, original, 3)
	t.Log("real MySQL async intake recovered COMMIT loss before commit and after commit without losing originals or duplicating task/outbox")
}

func assertSyntheticOriginals(t *testing.T, root string, expected []byte, count int) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != count {
		t.Fatalf("synthetic original count=%d, want %d", len(entries), count)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			t.Fatal("unexpected directory in private synthetic originals")
		}
		data, err := os.ReadFile(filepath.Join(root, entry.Name()))
		if err != nil || !bytes.Equal(data, expected) {
			t.Fatal("a staged synthetic original was lost or changed")
		}
	}
}

func multipartBoundary(body []byte) string {
	const prefix = "--"
	lineEnd := bytes.Index(body, []byte("\r\n"))
	if lineEnd < len(prefix) || !bytes.HasPrefix(body, []byte(prefix)) {
		return ""
	}
	return string(body[len(prefix):lineEnd])
}
