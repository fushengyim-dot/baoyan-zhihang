package adapter

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"group-platform/internal/handler"
	"group-platform/internal/repository"
	"group-platform/internal/service"
)

type failTeacherUploadStore struct {
	TeacherUploadStore
	committed bool
}

func (s failTeacherUploadStore) Save(ctx context.Context, d repository.TeacherOriginalReference) error {
	if s.committed {
		if err := s.TeacherUploadStore.Save(ctx, d); err != nil {
			return err
		}
	}
	return repository.ErrOriginalCommitUnknown
}

func TestIsolatedTeacherUploadHTTPMySQL(t *testing.T) {
	const dsn = "root@tcp(127.0.0.1:3306)/account_migration_test?parseTime=true"
	if os.Getenv("ACCOUNT_MIGRATION_TEST_DSN") != dsn || os.Getenv("ACCOUNT_MIGRATION_ISOLATED") != "1" {
		t.Skip("requires isolated MySQL")
	}
	for _, name := range []string{"REAL_TEACHER_OCR_EXECUTABLE", "REAL_TEACHER_OCR_FIXTURE", "REAL_TEACHER_SCANNED_PDF"} {
		if os.Getenv(name) == "" {
			t.Fatalf("real OCR acceptance requires %s", name)
		}
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	if err = MigrateN3(ctx, db); err != nil {
		t.Fatal(err)
	}
	accounts := service.Accounts{Store: &AccountStore{DB: db}}
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tokens := map[string]string{}
	for _, role := range []string{"teacher", "student", "other"} {
		username := role + suffix
		password := "synthetic-only-" + suffix
		if role == "student" {
			err = accounts.RegisterStudent(ctx, username, password)
		} else {
			err = accounts.AdminCreateTeacher(ctx, username, password)
		}
		if err != nil {
			t.Fatal(err)
		}
		actor, e := accounts.Authenticate(ctx, username, password)
		if e != nil {
			t.Fatal(e)
		}
		tokens[role] = "synthetic-" + role + suffix
		if err = accounts.CreateSession(ctx, actor.ID, tokens[role], ""); err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	store := TeacherUploadStore{DB: db, Root: root}
	pdf, err := NewTeacherPDF()
	if err != nil {
		t.Fatal(err)
	}
	defer pdf.Close()
	divisor, err := strconv.Atoi(os.Getenv("REAL_TEACHER_OCR_SCALE_DIVISOR"))
	if err != nil || divisor < 1 || divisor > 4 {
		t.Fatal("real OCR acceptance requires scale divisor 1-4")
	}
	extractor := TesseractTeacherOCR{Executable: os.Getenv("REAL_TEACHER_OCR_EXECUTABLE"), TempDir: root, ScaleDivisor: divisor}
	makeHandler := func(s service.TeacherUploadStore) http.Handler {
		upload := handler.WithTeacherUpload(http.NotFoundHandler(), accounts, service.TeacherUpload{Files: TeacherOriginalStager{Root: root}, Store: s, OCR: extractor, Documents: TeacherDocuments{OCR: extractor, PDF: pdf}})
		return handler.WithTeacherReviews(upload, accounts, service.TeacherReviews{Store: TeacherReviewStore{DB: db}, Originals: s})
	}
	h := makeHandler(store)
	fixturePNG, err := os.ReadFile(os.Getenv("REAL_TEACHER_OCR_FIXTURE"))
	if err != nil {
		t.Fatal("real OCR PNG fixture unavailable")
	}
	img := bytes.NewBuffer(fixturePNG)
	sendFile := func(h http.Handler, role, key, name string, content []byte) *httptest.ResponseRecorder {
		server := httptest.NewServer(h)
		defer server.Close()
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		mw.WriteField("title", "Synthetic notice")
		f, _ := mw.CreateFormFile("file", name)
		f.Write(content)
		mw.Close()
		r, err := http.NewRequest("POST", server.URL+"/api/v1/teacher-information/documents", &body)
		if err != nil {
			t.Error(err)
			return httptest.NewRecorder()
		}
		r.Header.Set("Content-Type", mw.FormDataContentType())
		r.Header.Set("Idempotency-Key", key)
		if role != "" {
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: tokens[role]})
		}
		w := httptest.NewRecorder()
		client := server.Client()
		client.Timeout = 35 * time.Second
		response, err := client.Do(r)
		if err != nil {
			t.Error(err)
			w.WriteHeader(503)
			return w
		}
		defer response.Body.Close()
		w.WriteHeader(response.StatusCode)
		if _, err = io.Copy(w.Body, response.Body); err != nil {
			t.Error(err)
		}
		return w
	}
	send := func(h http.Handler, role, key string) *httptest.ResponseRecorder {
		return sendFile(h, role, key, "synthetic.png", img.Bytes())
	}
	for _, tc := range []struct {
		role string
		want int
	}{{"", 401}, {"student", 403}} {
		if w := send(h, tc.role, "denied"); w.Code != tc.want {
			t.Fatalf("role %s: %d", tc.role, w.Code)
		}
	}
	files, _ := os.ReadDir(root)
	if len(files) != 0 {
		t.Fatal("unauthorized file persisted")
	}
	key := "success-" + suffix
	w := send(h, "teacher", key)
	if w.Code != 201 {
		t.Fatalf("upload %d %s", w.Code, w.Body.String())
	}
	var result struct {
		Data service.TeacherUploadResult `json:"data"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	id := result.Data.ID
	{
		var text string
		if err = db.QueryRowContext(ctx, `SELECT extracted_text FROM teacher_source_documents WHERE id=?`, id).Scan(&text); err != nil {
			t.Fatal(err)
		}
		if strings.Join(strings.Fields(text), "") != "研究生招生通知中文识别测试" {
			t.Fatal("persisted real OCR text incorrect")
		}
	}
	data, e := os.ReadFile(filepath.Join(root, id))
	if e != nil || !bytes.Equal(data, img.Bytes()) {
		t.Fatal("original bytes mismatch")
	}
	if w = send(h, "teacher", key); w.Code != 201 {
		t.Fatal("replay failed")
	}
	files, _ = os.ReadDir(root)
	if len(files) != 1 {
		t.Fatal("replay duplicated file")
	}
	check := func(role string) int {
		r := httptest.NewRequest("GET", "/api/v1/teacher-information/documents/"+id+"/integrity", nil)
		r.AddCookie(&http.Cookie{Name: "n3_session", Value: tokens[role]})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if check("teacher") != 200 || check("other") != 404 {
		t.Fatal("integrity or ownership failed")
	}
	if err = os.WriteFile(filepath.Join(root, id), []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if check("teacher") != 503 {
		t.Fatal("tamper not detected")
	}
	if w = send(makeHandler(failTeacherUploadStore{store, false}), "teacher", "unknown-"+suffix); w.Code != 503 {
		t.Fatal("uncommitted outcome accepted")
	}
	files, _ = os.ReadDir(root)
	if len(files) != 2 {
		t.Fatal("uncertain original lost")
	}
	if w = send(makeHandler(failTeacherUploadStore{store, true}), "teacher", "committed-"+suffix); w.Code != 201 {
		t.Fatal("confirmed commit not recovered")
	}
	files, _ = os.ReadDir(root)
	if len(files) != 3 {
		t.Fatal("committed original lost")
	}
	for _, after := range []bool{false, true} {
		address, fired := commitFaultProxy(t, after)
		faultDB, e := sql.Open("mysql", "root@tcp("+address+")/account_migration_test?parseTime=true&timeout=3s&readTimeout=5s&writeTimeout=5s")
		if e != nil {
			t.Fatal(e)
		}
		faultStore := TeacherUploadStore{DB: faultDB, Root: root}
		w = send(makeHandler(faultStore), "teacher", fmt.Sprintf("socket-%t-%s", after, suffix))
		want := 503
		if after {
			want = 201
		}
		faultDB.Close()
		if !fired.Load() || w.Code != want {
			t.Fatalf("socket interruption after=%t fired=%t status=%d", after, fired.Load(), w.Code)
		}
	}
	files, _ = os.ReadDir(root)
	if len(files) != 5 {
		t.Fatal("socket interruption lost originals")
	}
	report, err := ReconcileTeacherOriginals(ctx, db, root)
	if err != nil {
		t.Fatal(err)
	}
	var unreferenced, intact int
	for _, item := range report {
		if item.State == "unreferenced-retained" {
			unreferenced++
		}
		if item.State == "intact" {
			intact++
		}
	}
	if unreferenced != 2 || intact != 2 {
		t.Fatalf("reconciliation: unreferenced=%d intact=%d", unreferenced, intact)
	}
	files, _ = os.ReadDir(root)
	if len(files) != 5 {
		t.Fatal("reconciliation deleted originals")
	}
	t.Log("real MySQL HTTP chain and socket loss before COMMIT / after COMMIT response passed")
	results := make(chan *httptest.ResponseRecorder, 6)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- send(h, "teacher", "concurrent-"+suffix) }()
	}
	wg.Wait()
	close(results)
	commonID := ""
	for response := range results {
		if response.Code != 201 {
			t.Fatalf("concurrent upload: %d", response.Code)
		}
		var result struct {
			Data service.TeacherUploadResult `json:"data"`
		}
		if err = json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if commonID == "" {
			commonID = result.Data.ID
		}
		if commonID != result.Data.ID {
			t.Fatal("concurrent ids differ")
		}
	}
	var count int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_source_documents WHERE idempotency_key=?`, "concurrent-"+suffix).Scan(&count); err != nil || count != 1 {
		t.Fatal("concurrent reference duplicated")
	}
	fixtures := []struct {
		name, text string
		data       []byte
	}{{"synthetic.docx", "Synthetic DOCX notice", syntheticDOCX(docxStart + `<w:p><w:r><w:t>Synthetic DOCX notice</w:t></w:r></w:p>` + docxEnd)}, {"synthetic.pdf", "Synthetic admission notice", syntheticTextPDF()}}
	if path := os.Getenv("REAL_TEACHER_SCANNED_PDF"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		fixtures = append(fixtures, struct {
			name, text string
			data       []byte
		}{"scanned.pdf", "研究生招生通知中文识别测试", data})
	}
	var reviewedID string
	for _, fixture := range fixtures {
		response := sendFile(h, "teacher", strings.ReplaceAll(fixture.name, ".", "-")+suffix, fixture.name, fixture.data)
		if response.Code != 201 {
			t.Fatalf("%s upload %d: %s", fixture.name, response.Code, response.Body.String())
		}
		var record struct {
			Data service.TeacherUploadResult `json:"data"`
		}
		if err = json.Unmarshal(response.Body.Bytes(), &record); err != nil {
			t.Fatal(err)
		}
		var text, format string
		if err = db.QueryRowContext(ctx, `SELECT extracted_text,document_format FROM teacher_source_documents WHERE id=?`, record.Data.ID).Scan(&text, &format); err != nil {
			t.Fatal(err)
		}
		if strings.Join(strings.Fields(text), "") != strings.Join(strings.Fields(fixture.text), "") {
			t.Fatalf("%s unexpected extracted text: %q", fixture.name, text)
		}
		original, err := os.ReadFile(filepath.Join(root, record.Data.ID))
		if err != nil || !bytes.Equal(original, fixture.data) {
			t.Fatal("document original changed")
		}
		if !strings.HasSuffix(fixture.name, "."+format) {
			t.Fatal("wrong format")
		}
		reviewedID = record.Data.ID
	}
	server := httptest.NewServer(h)
	defer server.Close()
	call := func(role, method, path, body string) *httptest.ResponseRecorder {
		r, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if role != "" {
			r.AddCookie(&http.Cookie{Name: "n3_session", Value: tokens[role]})
		}
		r.Header.Set("Content-Type", "application/json")
		response, err := server.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		w := httptest.NewRecorder()
		w.WriteHeader(response.StatusCode)
		io.Copy(w.Body, response.Body)
		return w
	}
	path := "/api/v1/teacher-information/documents/" + reviewedID
	for _, tc := range []struct {
		role string
		want int
	}{{"", 401}, {"student", 403}, {"other", 404}} {
		if w := call(tc.role, "GET", path+"/review", ""); w.Code != tc.want {
			t.Fatalf("review ownership: %s %d", tc.role, w.Code)
		}
	}
	query := "review-" + suffix
	input, _ := json.Marshal(repository.ReviewInput{Text: query, Institution: "Synthetic University", OfficialURL: "https://example.invalid/notice", ExpectedVersion: 0})
	if w := call("teacher", "PUT", path+"/review", string(input)); w.Code != 200 {
		t.Fatalf("review save %d %s", w.Code, w.Body.String())
	}
	if w := call("teacher", "PUT", path+"/review", string(input)); w.Code != 200 {
		t.Fatal("review replay failed")
	}
	searchPath := "/api/v1/published-documents?q=" + query
	if w := call("", "GET", searchPath, ""); w.Code != 401 {
		t.Fatal("anonymous search allowed")
	}
	checkSearch := func(want int) {
		w := call("student", "GET", searchPath, "")
		var result struct {
			Data []repository.PublishedChunk `json:"data"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Data) != want {
			t.Fatalf("search expected %d got %d %s", want, w.Code, w.Body.String())
		}
	}
	checkSearch(0)
	if _, err = db.ExecContext(ctx, `CREATE TRIGGER teacher_lifecycle_test_fail_insert BEFORE INSERT ON teacher_document_chunks FOR EACH ROW SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='synthetic index failure'`); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(`DROP TRIGGER IF EXISTS teacher_lifecycle_test_fail_insert`)
	if w := call("teacher", "POST", path+"/publish", `{"version":1}`); w.Code != 503 {
		t.Fatal("index fault did not reject publish")
	}
	checkSearch(0)
	var state string
	if err = db.QueryRowContext(ctx, `SELECT status FROM teacher_document_reviews WHERE document_id=?`, reviewedID).Scan(&state); err != nil || state != "reviewed" {
		t.Fatal("failed index changed publication")
	}
	if _, err = db.ExecContext(ctx, `DROP TRIGGER teacher_lifecycle_test_fail_insert`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if w := call("teacher", "POST", path+"/publish", `{"version":1}`); w.Code != 200 {
			t.Fatalf("publish %d %s", w.Code, w.Body.String())
		}
	}
	checkSearch(1)
	if w := call("teacher", "POST", path+"/withdraw", `{"version":1}`); w.Code != 200 {
		t.Fatal("withdraw failed")
	}
	checkSearch(0)
	if w := call("teacher", "POST", path+"/publish", `{"version":2}`); w.Code != 409 {
		t.Fatal("stale publish accepted")
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_document_events WHERE document_id=?`, reviewedID).Scan(&count); err != nil || count != 3 {
		t.Fatalf("audit count %d %v", count, err)
	}
	if w := call("teacher", "POST", path+"/publish", `{"version":1}`); w.Code != 200 {
		t.Fatal("republish failed")
	}
	input2, _ := json.Marshal(repository.ReviewInput{Text: "changed-" + query, Institution: "Changed University", OfficialURL: "https://example.invalid/revised", ExpectedVersion: 1})
	if w := call("teacher", "PUT", path+"/review", string(input2)); w.Code != 200 {
		t.Fatal("published draft edit failed")
	}
	checkSearch(1)
	var oldText, oldInstitution string
	if err = db.QueryRowContext(ctx, `SELECT corrected_text,institution FROM teacher_document_revisions WHERE document_id=? AND version=1`, reviewedID).Scan(&oldText, &oldInstitution); err != nil || oldText != query || oldInstitution != "Synthetic University" {
		t.Fatal("immutable revision changed")
	}
	chunks, err := (TeacherReviewStore{DB: db}).SearchPublished(ctx, query)
	if err != nil || len(chunks) != 1 || chunks[0].Institution != "Synthetic University" || chunks[0].Text != query {
		t.Fatal("draft replaced public revision")
	}
	if _, err = db.ExecContext(ctx, `UPDATE synthetic_accounts SET active=FALSE WHERE id=(SELECT submitted_by FROM teacher_source_documents WHERE id=?)`, reviewedID); err != nil {
		t.Fatal(err)
	}
	checkSearch(1)
	if err = MigrateN3(ctx, db); err != nil {
		t.Fatal("repeat migration failed")
	}

	if _, err = db.ExecContext(ctx, `UPDATE synthetic_accounts SET active=TRUE WHERE id=(SELECT submitted_by FROM teacher_source_documents WHERE id=?)`, reviewedID); err != nil {
		t.Fatal(err)
	}
	gate := make(chan struct{})
	statuses := make(chan int, 2)
	for _, text := range []string{"race-a-" + query, "race-b-" + query} {
		wg.Add(1)
		go func(text string) {
			defer wg.Done()
			body, _ := json.Marshal(repository.ReviewInput{Text: text, Institution: "Synthetic University", OfficialURL: "https://example.invalid/race", ExpectedVersion: 2})
			<-gate
			statuses <- call("teacher", "PUT", path+"/review", string(body)).Code
		}(text)
	}
	close(gate)
	wg.Wait()
	close(statuses)
	ok, conflicts := 0, 0
	for code := range statuses {
		if code == 200 {
			ok++
		}
		if code == 409 {
			conflicts++
		}
	}
	if ok != 1 || conflicts != 1 {
		t.Fatalf("concurrent review success=%d conflict=%d", ok, conflicts)
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_document_revisions WHERE document_id=?`, reviewedID).Scan(&count); err != nil || count != 3 {
		t.Fatal("revision count mismatch")
	}
	gate = make(chan struct{})
	statuses = make(chan int, 2)
	for _, action := range []string{"publish", "withdraw"} {
		wg.Add(1)
		go func(action string) {
			defer wg.Done()
			<-gate
			statuses <- call("teacher", "POST", path+"/"+action, `{"version":3}`).Code
		}(action)
	}
	close(gate)
	wg.Wait()
	close(statuses)
	completed := 0
	for code := range statuses {
		completed++
		if code != 200 {
			t.Fatalf("concurrent transition %d", code)
		}
	}
	if completed != 2 {
		t.Fatal("missing transition response")
	}
	var pointers, chunksCount int
	if err = db.QueryRowContext(ctx, `SELECT status FROM teacher_document_reviews WHERE document_id=?`, reviewedID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_document_publication WHERE document_id=?`, reviewedID).Scan(&pointers); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM teacher_document_chunks WHERE document_id=?`, reviewedID).Scan(&chunksCount); err != nil {
		t.Fatal(err)
	}
	if state == "published" {
		if pointers != 1 || chunksCount != 1 {
			t.Fatal("partial publish")
		}
		checkSearch(1)
	} else if state == "withdrawn" {
		if pointers != 0 || chunksCount != 0 {
			t.Fatal("partial withdrawal")
		}
		checkSearch(0)
	} else {
		t.Fatal("unexpected final state")
	}
	t.Log("concurrent review and publication/withdrawal consistency passed")

}
