package adapter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"github.com/DATA-DOG/go-sqlmock"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractionOriginalIncludedInReconciliation(t *testing.T) {
	s, m := extractionMock(t)
	root := t.TempDir()
	id := extractionTestDocument().ID
	data := []byte("synthetic pending original")
	sum := sha256.Sum256(data)
	if err := os.WriteFile(filepath.Join(root, id), data, 0600); err != nil {
		t.Fatal(err)
	}
	m.ExpectQuery("SELECT file_key FROM teacher_source_documents UNION SELECT id AS file_key FROM teacher_extraction_tasks").WillReturnRows(sqlmock.NewRows([]string{"file_key"}).AddRow(id))
	m.ExpectQuery("SELECT sha256,size_bytes FROM teacher_source_documents WHERE file_key=\\?").WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"sha256", "size_bytes"}))
	m.ExpectQuery("SELECT JSON_UNQUOTE\\(JSON_EXTRACT\\(metadata").WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"sha256", "size_bytes"}).AddRow(hex.EncodeToString(sum[:]), len(data)))
	report, err := ReconcileTeacherOriginals(context.Background(), s.DB, root)
	if err != nil || len(report) != 1 || report[0].Key != id || report[0].State != "intact" {
		t.Fatalf("report=%v err=%v", report, err)
	}
	got, err := os.ReadFile(filepath.Join(root, id))
	if err != nil || string(got) != string(data) {
		t.Fatal("original changed")
	}
}

func TestTeacherOriginalDocumentReferenceVerifiedFirst(t *testing.T) {
	s, m := extractionMock(t)
	root := t.TempDir()
	id := extractionTestDocument().ID
	data := []byte("synthetic reviewed original")
	sum := sha256.Sum256(data)
	if err := os.WriteFile(filepath.Join(root, id), data, 0600); err != nil {
		t.Fatal(err)
	}
	m.ExpectQuery("SELECT sha256,size_bytes FROM teacher_source_documents WHERE file_key=\\?").WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"sha256", "size_bytes"}).AddRow(hex.EncodeToString(sum[:]), len(data)))
	if err := CheckTeacherOriginal(context.Background(), s.DB, root, id); err != nil {
		t.Fatalf("document original not verified: %v", err)
	}
	if err := m.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
