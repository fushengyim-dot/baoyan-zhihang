package service

import (
	"context"
	"errors"
	"group-platform/internal/repository"
	"sync"
	"testing"
)

type asyncMemoryTest struct {
	corruptStage      bool
	mu                sync.Mutex
	files             map[string][]byte
	tasks             map[string]repository.ExtractionTask
	active            bool
	saveErr           error
	commitBeforeError bool
	stageErr          error
	findErr           error
	reads             int
	enqueues          int
}

func newAsyncMemory() *asyncMemoryTest {
	return &asyncMemoryTest{files: map[string][]byte{}, tasks: map[string]repository.ExtractionTask{}, active: true}
}
func (m *asyncMemoryTest) ActiveTeacher(context.Context, string) (bool, error) { return m.active, nil }
func (m *asyncMemoryTest) Stage(_ context.Context, id string, b []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stageErr != nil {
		return m.stageErr
	}
	if _, ok := m.files[id]; ok {
		return errors.New("exists")
	}
	m.files[id] = append([]byte(nil), b...)
	if m.corruptStage {
		m.files[id] = []byte("corrupt staged bytes")
	}
	return nil
}
func (m *asyncMemoryTest) Read(_ context.Context, id string, _ int64) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reads++
	b, ok := m.files[id]
	if !ok {
		return nil, errors.New("missing")
	}
	return append([]byte(nil), b...), nil
}
func (m *asyncMemoryTest) FindTask(_ context.Context, actor, key string) (repository.ExtractionTask, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tasks[actor+"/"+key]
	return t, ok, m.findErr
}
func (m *asyncMemoryTest) Task(_ context.Context, actor, id string) (repository.ExtractionTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.tasks {
		if t.Document.TeacherID == actor && t.Document.ID == id {
			return t, nil
		}
	}
	return repository.ExtractionTask{}, ErrUploadNotFound
}
func (m *asyncMemoryTest) Enqueue(_ context.Context, d repository.TeacherOriginalReference) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.enqueues++
	key := d.TeacherID + "/" + d.IdempotencyKey
	if old, ok := m.tasks[key]; ok {
		if old.Document.RequestHash != d.RequestHash {
			return "", ErrUploadConflict
		}
		return old.Document.ID, nil
	}
	if m.saveErr == nil || m.commitBeforeError {
		m.tasks[key] = repository.ExtractionTask{Document: d, State: "pending"}
	}
	return d.ID, m.saveErr
}
func asyncInput() TeacherUploadInput {
	return TeacherUploadInput{TeacherID: "teacher-1", Key: "synthetic-key", Title: "Synthetic", FileName: "synthetic.pdf", Data: []byte("%PDF-1.7\nsynthetic signature test")}
}
func TestAsyncUploadNormalFailureBoundary(t *testing.T) {
	for _, name := range []string{"success", "replay", "conflict", "stage-error", "db-error", "unknown-committed", "unknown-uncommitted", "find-error", "revoked", "bad-file", "bad-title", "tampered", "revoked-at-commit", "staged-corrupt"} {
		t.Run(name, func(t *testing.T) {
			m := newAsyncMemory()
			s := TeacherAsyncUpload{Files: m, Originals: m, Store: m}
			in := asyncInput()
			if name == "replay" || name == "conflict" || name == "tampered" {
				first, e := s.Submit(context.Background(), in)
				if e != nil {
					t.Fatal(e)
				}
				if name == "conflict" {
					in.Title = "changed"
				}
				if name == "tampered" {
					m.files[first.ID] = []byte("tampered")
				}
			}
			switch name {
			case "staged-corrupt":
				m.corruptStage = true
			case "revoked-at-commit":
				m.saveErr = repository.ErrExtractionForbidden
				m.commitBeforeError = true
			case "stage-error":
				m.stageErr = errors.New("disk")
			case "db-error":
				m.saveErr = errors.New("db")
			case "unknown-committed":
				m.saveErr = repository.ErrOriginalCommitUnknown
				m.commitBeforeError = true
			case "unknown-uncommitted":
				m.saveErr = repository.ErrOriginalCommitUnknown
			case "find-error":
				m.findErr = errors.New("query")
			case "revoked":
				m.active = false
			case "bad-file":
				in.Data = []byte("not pdf")
			case "bad-title":
				in.Title = string([]byte{255})
			}
			result, err := s.Submit(context.Background(), in)
			good := name == "success" || name == "replay" || name == "unknown-committed"
			if good != (err == nil) {
				t.Fatalf("result=%v err=%v", result, err)
			}
			if good && (result.Status != "pending" || result.DocumentID != "" || len(m.tasks) != 1 || len(m.files) != 1) {
				t.Fatal("invalid acceptance")
			}
			if (name == "db-error" || name == "unknown-uncommitted") && (len(m.files) != 1 || len(m.tasks) != 0) {
				t.Fatal("original lost or false task")
			}
			if name == "conflict" && !errors.Is(err, ErrUploadConflict) {
				t.Fatal("conflict not detected")
			}
			if (name == "revoked" || name == "bad-file" || name == "bad-title" || name == "stage-error" || name == "find-error" || name == "staged-corrupt") && m.enqueues != 0 {
				t.Fatal("invalid request enqueued")
			}
		})
	}
}
func TestAsyncUploadConcurrentIdempotency(t *testing.T) {
	m := newAsyncMemory()
	s := TeacherAsyncUpload{Files: m, Originals: m, Store: m}
	var wg sync.WaitGroup
	ids := make(chan string, 8)
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); r, e := s.Submit(context.Background(), asyncInput()); ids <- r.ID; errs <- e }()
	}
	wg.Wait()
	close(ids)
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	expected := ""
	for id := range ids {
		if expected == "" {
			expected = id
		}
		if id != expected {
			t.Fatal("multiple task IDs")
		}
	}
	if len(m.tasks) != 1 || len(m.files) < 1 {
		t.Fatal("lost originals or duplicate task")
	}
}
func TestAsyncStatusOwnershipAndSafeState(t *testing.T) {
	m := newAsyncMemory()
	s := TeacherAsyncUpload{Files: m, Originals: m, Store: m}
	first, err := s.Submit(context.Background(), asyncInput())
	if err != nil {
		t.Fatal(err)
	}
	reads := m.reads
	if _, err = s.Status(context.Background(), "teacher-2", first.ID); !errors.Is(err, ErrUploadNotFound) {
		t.Fatal("other teacher read task")
	}
	for _, state := range []string{"pending", "processing", "succeeded", "failed", "unknown"} {
		task := m.tasks["teacher-1/synthetic-key"]
		task.State = state
		task.Attempts = 2
		task.FailureCode = "private secret and path"
		m.tasks["teacher-1/synthetic-key"] = task
		r, e := s.Status(context.Background(), "teacher-1", first.ID)
		if state == "unknown" {
			if e == nil {
				t.Fatal("unknown state exposed")
			}
			continue
		}
		if e != nil || r.Status != state || (state == "succeeded") != (r.DocumentID == first.ID) {
			t.Fatal(r, e)
		}
		if state == "failed" && r.FailureCode != "extraction_failed" {
			t.Fatal("private failure exposed")
		}
	}
	if m.reads != reads {
		t.Fatal("status read original")
	}
}
