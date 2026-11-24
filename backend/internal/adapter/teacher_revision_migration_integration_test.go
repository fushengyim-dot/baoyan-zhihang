package adapter

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// Test only additive migration recovery on newly-created synthetic databases.
// It does not delete prior test databases or claim backup/restore acceptance.
func TestIsolatedTeacherRevisionMigrationRecovery(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" || os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn {
		t.Skip("requires isolated MySQL")
	}
	admin, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	script, err := n3Migrations.ReadFile("migrations/006_teacher_document_revisions.sql")
	if err != nil {
		t.Fatal(err)
	}
	var statements []string
	for _, s := range strings.Split(string(script), ";") {
		if strings.TrimSpace(s) != "" {
			statements = append(statements, s)
		}
	}
	for prefix := 0; prefix <= len(statements); prefix++ {
		t.Run(fmt.Sprint(prefix), func(t *testing.T) {
			name := fmt.Sprintf("teacher_revision_recovery_%d_%d", time.Now().UnixNano(), prefix)
			// Identifier is generated entirely from fixed text and integer values.
			if _, err = admin.ExecContext(ctx, "CREATE DATABASE "+name+" CHARACTER SET utf8mb4"); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open("mysql", "root@tcp(127.0.0.1:3306)/"+name+"?parseTime=true")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err = db.ExecContext(ctx, `CREATE TABLE schema_migrations(version VARCHAR(32) PRIMARY KEY,applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
				t.Fatal(err)
			}
			for _, version := range []string{"001_n3_location", "002_local_account_auth", "004_teacher_source_documents", "005_teacher_document_reviews"} {
				sqlFile, err := n3Migrations.ReadFile("migrations/" + version + ".sql")
				if err != nil {
					t.Fatal(err)
				}
				for _, statement := range strings.Split(string(sqlFile), ";") {
					if strings.TrimSpace(statement) != "" {
						if _, err = db.ExecContext(ctx, statement); err != nil {
							t.Fatal(err)
						}
					}
				}
				if _, err = db.ExecContext(ctx, `INSERT INTO schema_migrations(version) VALUES(?)`, version); err != nil {
					t.Fatal(err)
				}
			}
			const id = "12345678-1234-4234-8234-123456789abc"
			const original = "Synthetic original extraction"
			const reviewed = "Synthetic reviewed publication"
			_, err = db.ExecContext(ctx, `INSERT INTO teacher_source_documents(id,title,institution,official_url,file_name,document_format,file_key,sha256,size_bytes,submitted_by,submitted_at,review_status,idempotency_key,request_hash,extracted_text,passages_json) VALUES(?,?,?,?,?,?,?,?,?,?,NOW(),'published',?,?,?,'[]')`, id, "Synthetic migration", "Synthetic University", "https://example.invalid", "synthetic.docx", "docx", id, strings.Repeat("a", 64), 42, id, "migration-synthetic", strings.Repeat("b", 64), original)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = db.ExecContext(ctx, `INSERT INTO teacher_document_reviews(document_id,corrected_text,institution,official_url,version,status) VALUES(?,?,?, ?,1,'published')`, id, reviewed, "Synthetic University", "https://example.invalid"); err != nil {
				t.Fatal(err)
			}
			for _, statement := range statements[:prefix] {
				if _, err = db.ExecContext(ctx, statement); err != nil {
					t.Fatal(err)
				}
			}
			for repeat := 0; repeat < 2; repeat++ {
				if err = MigrateN3(ctx, db); err != nil {
					t.Fatal(err)
				}
			}
			var gotOriginal, gotReviewed, hash string
			var version, revisionCount, pointerCount, receiptCount int
			if err = db.QueryRowContext(ctx, `SELECT extracted_text,sha256 FROM teacher_source_documents WHERE id=?`, id).Scan(&gotOriginal, &hash); err != nil {
				t.Fatal(err)
			}
			if err = db.QueryRowContext(ctx, `SELECT r.corrected_text,p.version FROM teacher_document_publication p JOIN teacher_document_revisions r ON r.document_id=p.document_id AND r.version=p.version WHERE p.document_id=?`, id).Scan(&gotReviewed, &version); err != nil {
				t.Fatal(err)
			}
			if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_document_revisions`).Scan(&revisionCount); err != nil {
				t.Fatal(err)
			}
			if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_document_publication`).Scan(&pointerCount); err != nil {
				t.Fatal(err)
			}
			if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version='006_teacher_document_revisions'`).Scan(&receiptCount); err != nil {
				t.Fatal(err)
			}
			if gotOriginal != original || hash != strings.Repeat("a", 64) || gotReviewed != reviewed || version != 1 || revisionCount != 1 || pointerCount != 1 || receiptCount != 1 {
				t.Fatal("migration lost or duplicated source/review/publication")
			}
		})
	}
}
