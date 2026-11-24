package service

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestChunkDocumentAutomaticWindowsAndUnicodeLocators(t *testing.T) {
	first := strings.Repeat("甲", 650)
	second := strings.Repeat("乙", 600)
	source := first + "\n\n" + second
	normalized, chunks, err := ChunkDocument(source, ChunkOptions{})
	if err != nil || len(chunks) < 2 {
		t.Fatalf("chunks=%d err=%v", len(chunks), err)
	}
	runes := []rune(normalized)
	for i, chunk := range chunks {
		if chunk.Sequence != i+1 || chunk.EndChar-chunk.StartChar > 800 {
			t.Fatalf("bad sequence/window: %+v", chunk)
		}
		if got := string(runes[chunk.StartChar:chunk.EndChar]); got != chunk.Text {
			t.Fatalf("locator text mismatch at sequence %d", i+1)
		}
	}
	if chunks[0].EndChar != 650 || chunks[1].StartChar >= chunks[0].EndChar {
		t.Fatalf("paragraph boundary or overlap missing: first=%+v second=%+v", chunks[0], chunks[1])
	}
}

func TestChunkDocumentCustomBoundsAndOverlap(t *testing.T) {
	source := strings.Repeat("界", 250)
	normalized, chunks, err := ChunkDocument(source, ChunkOptions{Strategy: "custom", MaxChars: 100, OverlapPercent: 50})
	if err != nil || len(chunks) < 4 {
		t.Fatalf("chunks=%d err=%v", len(chunks), err)
	}
	for i, chunk := range chunks {
		if utf8.RuneCountInString(chunk.Text) > 100 || chunk.Sequence != i+1 {
			t.Fatalf("custom bounds not applied: %+v", chunk)
		}
		if i > 0 && chunks[i-1].EndChar-chunk.StartChar < 1 {
			t.Fatalf("expected configured overlap, previous=%+v current=%+v", chunks[i-1], chunk)
		}
	}
	if normalized != source {
		t.Fatal("chunking changed the normalized source without preprocessing")
	}
	if _, _, err := ChunkDocument(source, ChunkOptions{Strategy: "custom", MaxChars: 99}); err == nil {
		t.Fatal("invalid custom size was accepted")
	}
}

func TestChunkDocumentPreprocessingOffsetsUseNormalizedText(t *testing.T) {
	source := "  甲   email a.b@example.com  https://example.org/info  乙  "
	normalized, chunks, err := ChunkDocument(source, ChunkOptions{RemoveURLs: true, RemoveEmails: true, FoldWhitespace: true})
	if err != nil {
		t.Fatal(err)
	}
	if normalized != "甲 email 乙" || len(chunks) != 1 {
		t.Fatalf("unexpected normalized result %q, chunks=%d", normalized, len(chunks))
	}
	if got := string([]rune(normalized)[chunks[0].StartChar:chunks[0].EndChar]); got != chunks[0].Text {
		t.Fatalf("normalized locator mismatch: got %q chunk %q", got, chunks[0].Text)
	}
}

func TestChunkDocumentHierarchyRetainsHeadingContext(t *testing.T) {
	body := strings.Repeat("正文", 500)
	source := "# 总标题\n" + body + "\n## 子标题\n子内容"
	normalized, chunks, err := ChunkDocument(source, ChunkOptions{Strategy: "hierarchy"})
	if err != nil || len(chunks) < 3 {
		t.Fatalf("chunks=%d err=%v", len(chunks), err)
	}
	if normalized != source {
		t.Fatal("hierarchy mode changed the source")
	}
	if chunks[0].Text == "# 总标题" || len(chunks[0].HeadingPath) != 1 || chunks[0].HeadingPath[0] != "总标题" {
		t.Fatalf("heading context not preserved: %+v", chunks[0])
	}
	foundChild := false
	for _, chunk := range chunks {
		if len(chunk.HeadingPath) == 2 && chunk.HeadingPath[1] == "子标题" {
			foundChild = true
		}
	}
	if !foundChild {
		t.Fatalf("nested heading context missing: %+v", chunks)
	}
}
