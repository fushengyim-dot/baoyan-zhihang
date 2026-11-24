package adapter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"group-platform/internal/repository"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestReportReplayIsolatedMySQL(t *testing.T) {
	dsn := os.Getenv("R5236_MYSQL_DSN")
	if dsn == "" {
		t.Skip("requires explicit isolated database")
	}
	if !strings.Contains(dsn, "@tcp(mysql:3306)/synthetic") {
		t.Fatal("unexpected test database")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}
	s := N3Store{DB: db}
	if _, _, err := s.ReportByKey(ctx, "n3-student-1", "shared"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatal("missing key not rejected")
	}
	if _, _, err := s.SaveProfile(ctx, "n3-student-1", "profile-key", "profile-hash", "profile-id", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM student_interaction_events WHERE account_id=? AND event_type='profile_saved' AND record_id=?`, "n3-student-1", "profile-id").Scan(&count); err != nil || count != 1 {
		t.Fatalf("profile event count=%d error=%v", count, err)
	}
	const n = 12
	start := make(chan struct{})
	results := make(chan string, n)
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			id, version, e := s.SaveReport(ctx, "n3-student-1", "profile-id", "shared", fmt.Sprintf("hash-%d", i), fmt.Sprintf("report-%d", i), []byte(`{}`), []byte(`[]`))
			if e != nil {
				errs <- e
				return
			}
			if version != 1 {
				errs <- fmt.Errorf("version=%d", version)
				return
			}
			results <- id
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Errorf("concurrent save: %v", e)
	}
	close(results)
	first := ""
	for id := range results {
		if first == "" {
			first = id
		}
		if id != first {
			t.Error("requests returned different reports")
		}
	}
	if first == "" {
		t.Fatal("no report returned")
	}
	id, version, err := s.ReportByKey(ctx, "n3-student-1", "shared")
	if err != nil || id != first || version != 1 {
		t.Fatal("replay lookup mismatch")
	}
	if _, _, err = s.ReportByKey(ctx, "n3-student-2", "shared"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatal("report leaked across students")
	}
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM location_reports WHERE account_id=? AND idempotency_key=?", "n3-student-1", "shared").Scan(&count); err != nil || count != 1 {
		t.Fatalf("count=%d error=%v", count, err)
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM student_interaction_events WHERE account_id=? AND event_type='positioning_generated' AND record_id=?`, "n3-student-1", first).Scan(&count); err != nil || count != 1 {
		t.Fatalf("positioning event count=%d error=%v", count, err)
	}
}
