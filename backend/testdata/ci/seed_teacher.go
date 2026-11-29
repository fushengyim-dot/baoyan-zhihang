package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"group-platform/internal/adapter"
	"group-platform/internal/service"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	if os.Getenv("APP_ENV") != "test" {
		fail()
	}
	dsn := os.Getenv("ACCOUNT_MIGRATION_TEST_DSN")
	username := os.Getenv("TEACHER_BROWSER_USERNAME")
	password := os.Getenv("TEACHER_BROWSER_PASSWORD")
	if !strings.Contains(dsn, "/account_migration_test?") || !strings.HasPrefix(username, "ci-teacher-") || password == "" {
		fail()
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fail()
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		fail()
	}
	accounts := service.Accounts{Store: &adapter.AccountStore{DB: db}}
	if err := accounts.AdminCreateTeacher(ctx, username, password); err != nil {
		fail()
	}
	identity, err := accounts.Authenticate(ctx, username, password)
	if err != nil || identity.Role != "teacher" {
		fail()
	}
	fmt.Println("synthetic browser teacher ready")
}

func fail() {
	fmt.Fprintln(os.Stderr, "synthetic browser teacher setup failed")
	os.Exit(1)
}
