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

func TestIsolatedAccountSessionLifecycleBoundaryExpiryAndRevocation(t *testing.T) {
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
	id := "life-" + suffix
	username := "lifecycle" + suffix
	store := &AccountStore{DB: db}
	if err = store.RegisterStudent(ctx, id, username, "synthetic-test-hash"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.DeleteAnyAccount(ctx, id) }()

	expiredToken := "expired-token-" + suffix
	if err = store.CreateAccountSession(ctx, id, expiredToken, ""); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE account_sessions SET expires_at=UTC_TIMESTAMP()-INTERVAL 1 SECOND WHERE token_hash=?`, hashToken(expiredToken)); err != nil {
		t.Fatal(err)
	}
	if _, _, err = store.ResolveAccountSession(ctx, expiredToken); !errors.Is(err, repository.ErrAccountNotFound) {
		t.Fatalf("expired session authorized: %v", err)
	}

	logoutToken := "logout-token-" + suffix
	if err = store.CreateAccountSession(ctx, id, logoutToken, ""); err != nil {
		t.Fatal(err)
	}
	if err = store.RevokeAccountSession(ctx, logoutToken); err != nil {
		t.Fatal(err)
	}
	if _, _, err = store.ResolveAccountSession(ctx, logoutToken); !errors.Is(err, repository.ErrAccountNotFound) {
		t.Fatalf("revoked session authorized: %v", err)
	}
}
