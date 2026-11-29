package adapter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"group-platform/internal/repository"
)

func TestIsolatedAccountSessionRotationTransaction(t *testing.T) {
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

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	id := "rotation-" + suffix
	username := "rotation" + suffix
	store := &AccountStore{DB: db}
	if err := store.RegisterStudent(ctx, id, username, "synthetic-test-hash"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.DeleteAnyAccount(ctx, id) }()

	if err := store.CreateAccountSession(ctx, id, "prior-token-"+suffix, ""); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateAccountSession(ctx, id, "conflicting-token-"+suffix, ""); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateAccountSession(ctx, id, "conflicting-token-"+suffix, "prior-token-"+suffix); err == nil {
		t.Fatal("duplicate replacement token unexpectedly succeeded")
	}
	if _, role, err := store.ResolveAccountSession(ctx, "prior-token-"+suffix); err != nil || role != "student" {
		t.Fatalf("failed replacement did not preserve prior session: role=%q err=%v", role, err)
	}
	if _, _, err := store.ResolveAccountSession(ctx, "conflicting-token-"+suffix); err != nil {
		t.Fatalf("failed replacement removed the existing conflicting session: %v", err)
	}

	replacement := "replacement-token-" + suffix
	prior := "prior-token-" + suffix
	if err := store.CreateAccountSession(ctx, id, replacement, prior); err != nil {
		t.Fatalf("successful session rotation failed: %v", err)
	}
	if _, _, err := store.ResolveAccountSession(ctx, prior); !errors.Is(err, repository.ErrAccountNotFound) {
		t.Fatalf("successful rotation retained prior session: %v", err)
	}
	if _, role, err := store.ResolveAccountSession(ctx, replacement); err != nil || role != "student" {
		t.Fatalf("successful rotation did not persist replacement: role=%q err=%v", role, err)
	}
}
