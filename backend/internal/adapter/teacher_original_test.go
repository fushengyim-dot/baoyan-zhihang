package adapter

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestTeacherOriginalExclusiveConcurrentWrites(t *testing.T) {
	root := t.TempDir()
	key := "00000000-0000-4000-8000-000000000001"
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, value := range []string{"first", "second"} {
		wg.Add(1)
		go func(value string) {
			defer wg.Done()
			results <- SaveTeacherOriginal(context.Background(), root, key, []byte(value))
		}(value)
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	got, err := os.ReadFile(filepath.Join(root, key))
	if err != nil || successes != 1 || (string(got) != "first" && string(got) != "second") {
		t.Fatal("exclusive write failed")
	}
}

func TestTeacherOriginalRejectsInvalidAndCancelled(t *testing.T) {
	root := t.TempDir()
	if SaveTeacherOriginal(context.Background(), root, "../invalid", []byte("a")) == nil {
		t.Fatal("invalid key accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if SaveTeacherOriginal(ctx, root, "00000000-0000-4000-8000-000000000002", []byte("a")) == nil {
		t.Fatal("cancelled write accepted")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal("unexpected original")
	}
}
