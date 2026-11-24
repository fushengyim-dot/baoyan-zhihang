package adapter

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type referenceDriver struct{}
type referenceConn struct{ state string }
type referenceRows struct {
	value int64
	read  bool
}

func TestOriginalRetainedWhenDatabaseUnavailable(t *testing.T) {
	db, err := sql.Open("mysql", "root@tcp(127.0.0.1:1)/unused")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	key := "00000000-0000-4000-8000-000000000093"
	err = service.StageOriginalAndCommit(context.Background(), TeacherOriginalStager{Root: root}, MySQLTeacherOriginalWriter{DB: db, Document: repository.TeacherOriginalReference{ID: key, SizeBytes: 3, SHA256: "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"}}, key, []byte("abc"))
	if err == nil {
		t.Fatal("database error not reported")
	}
	got, err := os.ReadFile(filepath.Join(root, key))
	if err != nil || string(got) != "abc" {
		t.Fatal("original was not retained")
	}
}

func TestOriginalMetadataMismatchDoesNotWriteFile(t *testing.T) {
	root := t.TempDir()
	key := "00000000-0000-4000-8000-000000000094"
	writer := MySQLTeacherOriginalWriter{Document: repository.TeacherOriginalReference{ID: key, SizeBytes: 3, SHA256: "incorrect"}}
	if service.StageOriginalAndCommit(context.Background(), TeacherOriginalStager{Root: root}, writer, key, []byte("abc")) == nil {
		t.Fatal("incorrect digest accepted")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal("file was written before validation")
	}
}

func (referenceDriver) Open(name string) (driver.Conn, error) {
	return &referenceConn{state: name}, nil
}
func (*referenceConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (*referenceConn) Close() error              { return nil }
func (*referenceConn) Begin() (driver.Tx, error) { return nil, errors.New("unexpected transaction") }
func (c *referenceConn) QueryContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Rows, error) {
	if c.state == "error" {
		return nil, errors.New("database unavailable")
	}
	if c.state == "present" {
		return &referenceRows{value: 1}, nil
	}
	return &referenceRows{}, nil
}
func (*referenceRows) Columns() []string { return []string{"found"} }
func (*referenceRows) Close() error      { return nil }
func (r *referenceRows) Next(dest []driver.Value) error {
	if r.read {
		return io.EOF
	}
	r.read = true
	dest[0] = r.value
	return nil
}

func TestTeacherOriginalReferencedFailsClosed(t *testing.T) {
	sql.Register("teacher-original-reference-test", referenceDriver{})
	for _, tc := range []struct {
		name    string
		want    bool
		wantErr bool
	}{{"present", true, false}, {"absent", false, false}, {"error", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := sql.Open("teacher-original-reference-test", tc.name)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			got, err := TeacherOriginalReferenced(context.Background(), db, "synthetic-key")
			if got != tc.want || (err != nil) != tc.wantErr {
				t.Fatalf("got %v, error %v", got, err)
			}
		})
	}
}
