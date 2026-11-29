package adapter

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"group-platform/internal/handler"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// Real HTTP/database intake acceptance; no OCR substitute or extraction is executed.
func TestRealAsyncHTTPMySQL(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" || os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn || os.Getenv("EXTRACTION_REAL_ISOLATED") != "1" {
		t.Skip("requires explicit isolated MySQL and private original directory")
	}
	parent := os.Getenv("EXTRACTION_REAL_ORIGINAL_DIR")
	if !filepath.IsAbs(parent) {
		t.Fatal("private original directory required")
	}
	suffix := extractionToken()[:16]
	root := filepath.Join(parent, "async-http-"+suffix)
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal("private test storage unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal("isolated database unavailable")
	}
	defer db.Close()
	if err = MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}
	accounts := service.Accounts{Store: &AccountStore{DB: db}}
	username := "teacher" + suffix
	password := "synthetic-only-" + suffix
	if err = accounts.AdminCreateTeacher(ctx, username, password); err != nil {
		t.Fatal(err)
	}
	actor, err := accounts.Authenticate(ctx, username, password)
	if err != nil {
		t.Fatal(err)
	}
	token := "synthetic-session-" + suffix
	if err = accounts.CreateSession(ctx, actor.ID, token, ""); err != nil {
		t.Fatal(err)
	}
	store := ExtractionStore{DB: db}
	id := ""
	defer func() {
		if id != "" {
			_, _ = db.ExecContext(context.Background(), `DELETE FROM teacher_extraction_outbox WHERE task_id=?`, id)
		}
	}()
	app := handler.WithTeacherAsyncUpload(http.NotFoundHandler(), true, accounts, service.TeacherAsyncUpload{Files: TeacherOriginalStager{Root: root}, Originals: TeacherExtractionOriginalReader{Root: root}, Store: store})
	const base = "/api/v1/teacher-information/extraction-tasks"
	send := func(method, path string) *httptest.ResponseRecorder {
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		mw.WriteField("title", "Synthetic async intake")
		f, _ := mw.CreateFormFile("file", "synthetic.pdf")
		f.Write([]byte("%PDF-1.7\nsynthetic intake only"))
		mw.Close()
		r := httptest.NewRequest(method, path, &b).WithContext(ctx)
		r.AddCookie(&http.Cookie{Name: "n3_session", Value: token})
		r.Header.Set("Content-Type", mw.FormDataContentType())
		r.Header.Set("Idempotency-Key", "concurrent-"+suffix)
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}
	var wg sync.WaitGroup
	results := make(chan *httptest.ResponseRecorder, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- send("POST", base) }()
	}
	wg.Wait()
	close(results)
	for w := range results {
		var out struct {
			Data service.ExtractionTaskResult `json:"data"`
		}
		if w.Code != 202 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatalf("intake status=%d", w.Code)
		}
		if id == "" {
			id = out.Data.ID
		}
		if id != out.Data.ID {
			t.Fatal("duplicate task")
		}
	}
	var tasks, outbox int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_extraction_tasks WHERE teacher_id=? AND idempotency_key=?`, actor.ID, "concurrent-"+suffix).Scan(&tasks); err != nil {
		t.Fatal("count unavailable")
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_extraction_outbox WHERE task_id=?`, id).Scan(&outbox); err != nil || tasks != 1 || outbox != 1 {
		t.Fatal("non-atomic or duplicate intake")
	}
	if err = CheckTeacherOriginal(ctx, db, root, id); err != nil {
		t.Fatal(err)
	}
	w := send("GET", base+"/"+id)
	if w.Code != 200 {
		t.Fatal("status unavailable")
	}
	lease, state, err := store.Claim(ctx, id)
	if err != nil || state != repository.ExtractionClaimed {
		t.Fatal("claim unavailable")
	}
	if err = store.Fail(ctx, lease, "extraction_failed", false); err != nil {
		t.Fatal(err)
	}
	w = send("GET", base+"/"+id)
	var output struct {
		Data service.ExtractionTaskResult `json:"data"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &output) != nil || output.Data.Status != "failed" || output.Data.FailureCode != "extraction_failed" {
		t.Fatal("failed status not safe")
	}
	if _, err = os.Stat(filepath.Join(root, id)); err != nil {
		t.Fatal("failed task lost original")
	}
	// Only this test's actor/key are used. Existing queues, rows and originals are retained.
	t.Log(fmt.Sprintf("isolated intake verified: tasks=%d outbox=%d", tasks, outbox))
}
