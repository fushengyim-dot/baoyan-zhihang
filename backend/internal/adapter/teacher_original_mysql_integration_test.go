package adapter

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIsolatedOriginalReferenceMySQL(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn || os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" {
		t.Skip("requires isolated MySQL")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err = MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO synthetic_accounts(id,role,active) VALUES('synthetic-teacher','teacher',TRUE) ON DUPLICATE KEY UPDATE role='teacher',active=TRUE`); err != nil {
		t.Fatal(err)
	}
	key := "00000000-0000-4000-8000-000000000092"
	sum := sha256.Sum256([]byte("abc"))
	doc := repository.TeacherOriginalReference{ID: key, Title: "Synthetic notice", Institution: "Example", OfficialURL: "https://example.invalid/notice", FileName: "example.pdf", Format: "pdf", SHA256: hex.EncodeToString(sum[:]), SizeBytes: 3, TeacherID: "synthetic-teacher", IdempotencyKey: "synthetic-original-92", RequestHash: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", ExtractedText: "example", PassagesJSON: "[]", SubmittedAt: time.Now().UTC()}
	files := TeacherOriginalStager{Root: t.TempDir()}
	if err = service.StageOriginalAndCommit(ctx, files, MySQLTeacherOriginalWriter{DB: db, Document: doc}, key, []byte("abc")); err != nil {
		t.Fatal(err)
	}
	got, err := TeacherOriginalReferenced(ctx, db, key)
	if err != nil || !got {
		t.Fatalf("reference not found: %v", err)
	}
	if err = CheckTeacherOriginal(ctx, db, files.Root, key); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(files.Root, key), []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = CheckTeacherOriginal(ctx, db, files.Root, key); err == nil {
		t.Fatal("modified original accepted")
	}
}
