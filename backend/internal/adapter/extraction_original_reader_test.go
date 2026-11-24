package adapter

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractionOriginalReaderBoundaries(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000001"
	for _, name := range []string{"valid", "oversize", "missing", "directory", "traversal", "cancelled", "invalid-limit"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			key := id
			limit := int64(32)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			path := filepath.Join(root, id)
			if name == "directory" {
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			} else if name != "missing" {
				if err := os.WriteFile(path, []byte("synthetic original"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			switch name {
			case "oversize":
				limit = 2
			case "traversal":
				key = "../" + id
			case "cancelled":
				cancel()
			case "invalid-limit":
				limit = 0
			}
			got, err := (TeacherExtractionOriginalReader{Root: root}).Read(ctx, key, limit)
			if name == "valid" {
				if err != nil || string(got) != "synthetic original" {
					t.Fatalf("read=%q err=%v", got, err)
				}
			} else if err == nil || got != nil {
				t.Fatalf("unsafe read accepted: %q", got)
			}
			if err != nil && err.Error() != "extraction original unavailable" {
				t.Fatal("path details leaked")
			}
		})
	}
}
