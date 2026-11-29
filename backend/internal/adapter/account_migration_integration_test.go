package adapter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"os"
	"strings"
	"testing"
	"time"
)

const isolatedAccountMigrationDSN = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"

func openIsolatedAccountMigrationDB(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") == "" {
		t.Skip("requires explicitly enabled isolated MySQL")
	}
	if os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != isolatedAccountMigrationDSN || os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" {
		t.Fatal("refusing account migration test without the dedicated isolated MySQL configuration")
	}

	adminDSN := strings.Replace(isolatedAccountMigrationDSN, "/account_migration_test?", "/?", 1)
	admin, err := sql.Open("mysql", adminDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	for admin.PingContext(ctx) != nil {
		if ctx.Err() != nil {
			t.Fatal("isolated MySQL did not become ready")
		}
		time.Sleep(250 * time.Millisecond)
	}

	database := fmt.Sprintf("account_migration_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE `"+database+"` CHARACTER SET utf8mb4"); err != nil {
		t.Fatalf("create disposable isolated schema: %v", err)
	}
	dsn := strings.Replace(isolatedAccountMigrationDSN, "/account_migration_test?", "/"+database+"?", 1)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		_, _ = admin.ExecContext(context.Background(), "DROP DATABASE `"+database+"`")
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		dropCtx, dropCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer dropCancel()
		if _, err := admin.ExecContext(dropCtx, "DROP DATABASE `"+database+"`"); err != nil {
			t.Errorf("drop disposable isolated schema %s: %v", database, err)
		}
	})
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("connect to disposable isolated schema: %v", err)
	}
	return db
}

func TestIsolatedAccountMigrationRepeat(t *testing.T) {
	db := openIsolatedAccountMigrationDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}

	for _, table := range []string{"synthetic_accounts", "synthetic_sessions", "student_profiles", "location_reports", "account_credentials", "account_sessions", "student_volunteer_plans", "student_interaction_events", "teacher_catalog_records", "teacher_catalog_events", "embedding_daily_usage", "embedding_usage_reservations"} {
		var count int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name=?`, table).Scan(&count); err != nil || count != 1 {
			t.Fatalf("table %s missing after empty-database migration: count=%d err=%v", table, count, err)
		}
	}
	if err := MigrateN3(ctx, db); err != nil {
		t.Fatalf("repeat empty-database migration: %v", err)
	}
	var receipts, accounts, credentials, sessions int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version IN ('001_n3_location','002_local_account_auth','004_teacher_source_documents','005_teacher_document_reviews','006_teacher_document_revisions','007_teacher_extraction','008_student_volunteer_plans','009_student_interaction_events','010_teacher_program_catalog','011_embedding_usage_budget')`).Scan(&receipts); err != nil || receipts != 10 {
		t.Fatalf("migration receipts=%d err=%v", receipts, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM synthetic_accounts`).Scan(&accounts); err != nil || accounts != 3 {
		t.Fatalf("seeded legacy account count=%d err=%v", accounts, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_credentials`).Scan(&credentials); err != nil || credentials != 0 {
		t.Fatalf("new account credential rows=%d err=%v", credentials, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_sessions`).Scan(&sessions); err != nil || sessions != 0 {
		t.Fatalf("new account session rows=%d err=%v", sessions, err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO student_interaction_events(id,account_id,event_type,record_id,version_no,created_at) VALUES('event-migration-test','n3-student-1','profile_saved','profile-migration-test',1,UTC_TIMESTAMP(6))`); err != nil {
		t.Fatalf("insert interaction event for account-deletion check: %v", err)
	}
	if err := (N3Store{DB: db}).DeleteAccount(ctx, "n3-student-1"); err != nil {
		t.Fatalf("delete student account: %v", err)
	}
	var eventsAfterDelete int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM student_interaction_events WHERE account_id='n3-student-1'`).Scan(&eventsAfterDelete); err != nil || eventsAfterDelete != 0 {
		t.Fatalf("interaction events remain after account deletion: count=%d err=%v", eventsAfterDelete, err)
	}
}

// TestIsolatedAccountLegacyUpgrade starts with version 001 and synthetic legacy data.
func TestIsolatedAccountLegacyUpgrade(t *testing.T) {
	db := openIsolatedAccountMigrationDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `CREATE TABLE schema_migrations (version VARCHAR(32) PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	script, err := n3Migrations.ReadFile("migrations/001_n3_location.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range strings.Split(string(script), ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version) VALUES ('001_n3_location')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO synthetic_accounts(id,role,active) VALUES ('legacy-migration-student','student',TRUE)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO synthetic_sessions(token_hash,account_id,created_at,expires_at) VALUES (REPEAT('c',64),'legacy-migration-student',UTC_TIMESTAMP(),UTC_TIMESTAMP()+INTERVAL 1 HOUR)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO student_profiles(id,account_id,version_no,profile_json,idempotency_key,request_hash,created_at) VALUES ('legacy-profile','legacy-migration-student',1,'{"source":"legacy-profile"}','legacy-profile-key',REPEAT('a',64),UTC_TIMESTAMP())`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO location_reports(id,account_id,profile_id,version_no,report_json,evidence_json,idempotency_key,request_hash,created_at) VALUES ('legacy-report','legacy-migration-student','legacy-profile',1,'{"source":"legacy-report"}',JSON_ARRAY(),'legacy-report-key',REPEAT('b',64),UTC_TIMESTAMP())`); err != nil {
		t.Fatal(err)
	}

	for attempt := 0; attempt < 2; attempt++ {
		if err := MigrateN3(ctx, db); err != nil {
			t.Fatalf("migration attempt %d: %v", attempt+1, err)
		}
	}
	var role string
	if err := db.QueryRowContext(ctx, `SELECT role FROM synthetic_accounts WHERE id='legacy-migration-student' AND active=TRUE`).Scan(&role); err != nil || role != "student" {
		t.Fatalf("legacy account role=%q err=%v", role, err)
	}
	var sessions, profiles, reports, credentials, accountSessions int
	for _, check := range []struct {
		query string
		out   *int
	}{
		{`SELECT COUNT(*) FROM synthetic_sessions WHERE token_hash=REPEAT('c',64) AND account_id='legacy-migration-student'`, &sessions},
		{`SELECT COUNT(*) FROM student_profiles WHERE id='legacy-profile' AND account_id='legacy-migration-student' AND JSON_UNQUOTE(JSON_EXTRACT(profile_json,'$.source'))='legacy-profile'`, &profiles},
		{`SELECT COUNT(*) FROM location_reports WHERE id='legacy-report' AND account_id='legacy-migration-student' AND profile_id='legacy-profile' AND JSON_UNQUOTE(JSON_EXTRACT(report_json,'$.source'))='legacy-report'`, &reports},
		{`SELECT COUNT(*) FROM account_credentials`, &credentials},
		{`SELECT COUNT(*) FROM account_sessions`, &accountSessions},
	} {
		if err := db.QueryRowContext(ctx, check.query).Scan(check.out); err != nil {
			t.Fatal(err)
		}
	}
	if sessions != 1 || profiles != 1 || reports != 1 || credentials != 0 || accountSessions != 0 {
		t.Fatalf("legacy rows changed or auth data was synthesized: sessions=%d profiles=%d reports=%d credentials=%d accountSessions=%d", sessions, profiles, reports, credentials, accountSessions)
	}
	var receipts int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version IN ('001_n3_location','002_local_account_auth','004_teacher_source_documents','005_teacher_document_reviews','006_teacher_document_revisions','007_teacher_extraction','008_student_volunteer_plans','009_student_interaction_events','010_teacher_program_catalog','011_embedding_usage_budget')`).Scan(&receipts); err != nil || receipts != 10 {
		t.Fatalf("migration receipts=%d err=%v", receipts, err)
	}
}

func TestTeacherCatalogLifecycleMySQL(t *testing.T) {
	db := openIsolatedAccountMigrationDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := TeacherCatalogStore{DB: db}
	in := repository.CatalogInput{Kind: "mentor", Institution: "Synthetic University", College: "Computing", Name: "Synthetic mentor", Summary: "Synthetic research direction", SourceType: "official", SourceTitle: "Synthetic department page", SourceURL: "https://example.invalid/mentor", SourceDate: "2026-11-20"}
	first, err := store.CreateCatalog(ctx, "n3-teacher-1", "catalog-key-1", "hash-one", "00000000-0000-4000-8000-000000000101", in)
	if err != nil || first.Status != "draft" || first.Version != 1 {
		t.Fatalf("create=%+v err=%v", first, err)
	}
	replay, err := store.CreateCatalog(ctx, "n3-teacher-1", "catalog-key-1", "hash-one", "00000000-0000-4000-8000-000000000102", in)
	if err != nil || replay.ID != first.ID {
		t.Fatalf("idempotent replay=%+v err=%v", replay, err)
	}
	if _, err = store.CreateCatalog(ctx, "n3-teacher-1", "catalog-key-1", "different-hash", "00000000-0000-4000-8000-000000000103", in); !errors.Is(err, repository.ErrCatalogIdempotencyConflict) {
		t.Fatalf("key conflict=%v", err)
	}
	public, err := store.ListPublishedCatalog(ctx, 200)
	if err != nil || len(public) != 0 {
		t.Fatalf("draft visible to students: items=%+v err=%v", public, err)
	}
	updatedInput := in
	updatedInput.Summary = "Revised synthetic direction"
	updated, err := store.UpdateCatalog(ctx, "n3-teacher-1", first.ID, first.Version, updatedInput)
	if err != nil || updated.Status != "draft" || updated.Version != 2 {
		t.Fatalf("update=%+v err=%v", updated, err)
	}
	if _, err = store.UpdateCatalog(ctx, "n3-teacher-1", first.ID, first.Version, updatedInput); !errors.Is(err, repository.ErrCatalogConflict) {
		t.Fatalf("stale update=%v", err)
	}
	published, err := store.SetCatalogStatus(ctx, "n3-teacher-1", first.ID, updated.Version, true)
	if err != nil || published.Status != "published" || published.Version != 3 {
		t.Fatalf("publish=%+v err=%v", published, err)
	}
	public, err = store.ListPublishedCatalog(ctx, 200)
	if err != nil || len(public) != 1 || public[0].Summary != updatedInput.Summary {
		t.Fatalf("published list=%+v err=%v", public, err)
	}
	withdrawn, err := store.SetCatalogStatus(ctx, "n3-teacher-1", first.ID, published.Version, false)
	if err != nil || withdrawn.Status != "withdrawn" || withdrawn.Version != 4 {
		t.Fatalf("withdraw=%+v err=%v", withdrawn, err)
	}
	public, err = store.ListPublishedCatalog(ctx, 200)
	if err != nil || len(public) != 0 {
		t.Fatalf("withdrawn record remains public: %+v err=%v", public, err)
	}
	if err = (&AccountStore{DB: db}).DeleteAnyAccount(ctx, "n3-teacher-1"); err != nil {
		t.Fatal(err)
	}
	var retained int
	var creator sql.NullString
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*),MAX(created_by) FROM teacher_catalog_records WHERE id=?`, first.ID).Scan(&retained, &creator); err != nil || retained != 1 || creator.Valid {
		t.Fatalf("shared record lifecycle count=%d creator=%+v err=%v", retained, creator, err)
	}
}
