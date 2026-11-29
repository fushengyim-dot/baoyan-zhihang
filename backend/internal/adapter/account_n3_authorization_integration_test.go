package adapter

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"group-platform/internal/handler"
	"group-platform/internal/service"
)

func TestIsolatedAccountN3AuthorizationOwnership(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn || os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" {
		t.Skip("requires isolated MySQL")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	studentA, studentB, teacher := "ownera-"+suffix, "ownerb-"+suffix, "ownert-"+suffix
	userA, userB, teacherUser := "owner-a-"+suffix, "owner-b-"+suffix, "teacher-"+suffix
	accounts := &AccountStore{DB: db}
	defer func() {
		for _, id := range []string{studentA, studentB, teacher} {
			_ = accounts.DeleteAnyAccount(context.Background(), id)
		}
	}()
	for _, account := range []struct{ id, username, role string }{
		{studentA, userA, "student"},
		{studentB, userB, "student"},
		{teacher, teacherUser, "teacher"},
	} {
		var createErr error
		if account.role == "teacher" {
			createErr = accounts.CreateTeacher(ctx, account.id, account.username, "synthetic-test-hash")
		} else {
			createErr = accounts.RegisterStudent(ctx, account.id, account.username, "synthetic-test-hash")
		}
		if createErr != nil {
			t.Fatal(createErr)
		}
	}
	tokens := map[string]string{"student-a-token-" + suffix: studentA, "student-b-token-" + suffix: studentB, "teacher-token-" + suffix: teacher}
	for token, id := range tokens {
		if err := accounts.CreateAccountSession(ctx, id, token, ""); err != nil {
			t.Fatal(err)
		}
	}

	profileA, profileB := "profile-a-"+suffix, "profile-b-"+suffix
	reportA, reportB := "report-a-"+suffix, "report-b-"+suffix
	for _, row := range []struct{ id, owner, key, body string }{
		{profileA, studentA, "profile-a-" + suffix, `{"marker":"owner-a-profile"}`},
		{profileB, studentB, "profile-b-" + suffix, `{"marker":"owner-b-profile"}`},
	} {
		if _, err := db.ExecContext(ctx, `INSERT INTO student_profiles(id,account_id,version_no,profile_json,idempotency_key,request_hash,created_at) VALUES(?,?,1,?,?,?,UTC_TIMESTAMP())`, row.id, row.owner, row.body, row.key, strings.Repeat("a", 64)); err != nil {
			t.Fatal(err)
		}
	}
	for _, row := range []struct{ id, owner, profile, key, body string }{
		{reportA, studentA, profileA, "report-a-" + suffix, `{"summary":"owner-a-report"}`},
		{reportB, studentB, profileB, "report-b-" + suffix, `{"summary":"owner-b-report"}`},
	} {
		if _, err := db.ExecContext(ctx, `INSERT INTO location_reports(id,account_id,profile_id,version_no,report_json,evidence_json,idempotency_key,request_hash,created_at) VALUES(?,?,?,1,?,JSON_ARRAY(),?,?,UTC_TIMESTAMP())`, row.id, row.owner, row.profile, row.body, row.key, strings.Repeat("b", 64)); err != nil {
			t.Fatal(err)
		}
	}

	n3Store := N3Store{DB: db}
	n3 := service.N3{Store: service.AccountSessionStore{N3Store: n3Store, Accounts: accounts}}
	app := handler.WithAccountAuth(http.NotFoundHandler(), true, service.Accounts{Store: accounts}, n3)
	request := func(method, path, token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.AddCookie(&http.Cookie{Name: "n3_session", Value: token})
		}
		if method == http.MethodPost && path == "/api/v1/student-profiles" {
			req.Header.Set("Idempotency-Key", "profile-denied-"+suffix)
		}
		if method == http.MethodPost && path == "/api/v1/location-reports" {
			req.Header.Set("Idempotency-Key", "report-denied-"+suffix)
		}
		res := httptest.NewRecorder()
		app.ServeHTTP(res, req)
		return res
	}

	for _, tc := range []struct{ name, token, marker string }{
		{"student A only sees own profile", "student-a-token-" + suffix, "owner-a-profile"},
		{"student B only sees own profile", "student-b-token-" + suffix, "owner-b-profile"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := request(http.MethodGet, "/api/v1/student-profiles/me", tc.token, "")
			if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), tc.marker) {
				t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
			}
			other := "owner-b-profile"
			if tc.marker == other {
				other = "owner-a-profile"
			}
			if strings.Contains(res.Body.String(), other) {
				t.Fatal("profile response crossed account ownership")
			}
		})
	}

	ownReport := request(http.MethodGet, "/api/v1/location-reports/"+reportA, "student-a-token-"+suffix, "")
	if ownReport.Code != http.StatusOK || !strings.Contains(ownReport.Body.String(), "owner-a-report") {
		t.Fatalf("own report status=%d body=%s", ownReport.Code, ownReport.Body.String())
	}
	crossReport := request(http.MethodGet, "/api/v1/location-reports/"+reportB, "student-a-token-"+suffix, "")
	if crossReport.Code != http.StatusNotFound || strings.Contains(crossReport.Body.String(), "owner-b-report") {
		t.Fatalf("cross-owner report was not hidden: status=%d body=%s", crossReport.Code, crossReport.Body.String())
	}

	teacherToken := "teacher-token-" + suffix
	teacherProfiles := request(http.MethodGet, "/api/v1/teacher/student-profiles", teacherToken, "")
	if teacherProfiles.Code != http.StatusOK || !strings.Contains(teacherProfiles.Body.String(), "owner-a-profile") || !strings.Contains(teacherProfiles.Body.String(), "owner-b-profile") {
		t.Fatalf("teacher read did not include submitted profiles: status=%d body=%s", teacherProfiles.Code, teacherProfiles.Body.String())
	}
	teacherReport := request(http.MethodGet, "/api/v1/teacher/location-reports/"+reportA, teacherToken, "")
	if teacherReport.Code != http.StatusOK || !strings.Contains(teacherReport.Body.String(), "owner-a-report") {
		t.Fatalf("teacher report read status=%d body=%s", teacherReport.Code, teacherReport.Body.String())
	}
	if got := request(http.MethodGet, "/api/v1/teacher/student-profiles", "student-a-token-"+suffix, "").Code; got != http.StatusForbidden {
		t.Fatalf("student teacher-list status=%d want=%d", got, http.StatusForbidden)
	}
	if got := request(http.MethodGet, "/api/v1/teacher/location-reports/"+reportA, "student-a-token-"+suffix, "").Code; got != http.StatusForbidden {
		t.Fatalf("student teacher-report status=%d want=%d", got, http.StatusForbidden)
	}

	profileInput := `{"institution":"示例本科院校甲","grade":1,"major":"计算机","summary":"合成成绩区间A","experiences":[],"preferences":[]}`
	studentWrite := request(http.MethodPost, "/api/v1/student-profiles", "student-a-token-"+suffix, profileInput)
	if studentWrite.Code != http.StatusCreated {
		t.Fatalf("student profile write status=%d body=%s", studentWrite.Code, studentWrite.Body.String())
	}
	var savedProfileID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM student_profiles WHERE account_id=? AND idempotency_key=?`, studentA, "profile-denied-"+suffix).Scan(&savedProfileID); err != nil {
		t.Fatalf("student profile was not stored under session owner: %v", err)
	}
	if savedProfileID == "" {
		t.Fatal("student profile write returned empty id")
	}

	var profilesBefore, reportsBefore int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM student_profiles WHERE account_id IN (?,?)`, studentA, studentB).Scan(&profilesBefore); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM location_reports WHERE account_id IN (?,?)`, studentA, studentB).Scan(&reportsBefore); err != nil {
		t.Fatal(err)
	}
	if got := request(http.MethodPost, "/api/v1/student-profiles", teacherToken, profileInput).Code; got != http.StatusForbidden {
		t.Fatalf("teacher profile write status=%d want=%d", got, http.StatusForbidden)
	}
	if got := request(http.MethodPost, "/api/v1/location-reports", teacherToken, `{}`).Code; got != http.StatusForbidden {
		t.Fatalf("teacher report write status=%d want=%d", got, http.StatusForbidden)
	}
	if got := request(http.MethodGet, "/api/v1/student-profiles/me", "", "").Code; got != http.StatusUnauthorized {
		t.Fatalf("anonymous profile read status=%d want=%d", got, http.StatusUnauthorized)
	}
	var profilesAfter, reportsAfter int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM student_profiles WHERE account_id IN (?,?)`, studentA, studentB).Scan(&profilesAfter); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM location_reports WHERE account_id IN (?,?)`, studentA, studentB).Scan(&reportsAfter); err != nil {
		t.Fatal(err)
	}
	if profilesAfter != profilesBefore || reportsAfter != reportsBefore {
		t.Fatalf("denied role changed business rows: profiles %d->%d reports %d->%d", profilesBefore, profilesAfter, reportsBefore, reportsAfter)
	}
}
