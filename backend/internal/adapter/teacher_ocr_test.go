package adapter

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestRealTeacherOCRSyntheticFixture(t *testing.T) {
	exe, fixture := os.Getenv("REAL_TEACHER_OCR_EXECUTABLE"), os.Getenv("REAL_TEACHER_OCR_FIXTURE")
	if exe == "" || fixture == "" {
		t.Skip("requires explicitly configured real OCR and synthetic fixture")
	}
	data, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	divisor := 1
	if value := os.Getenv("REAL_TEACHER_OCR_SCALE_DIVISOR"); value != "" {
		divisor, err = strconv.Atoi(value)
		if err != nil {
			t.Fatal(err)
		}
	}
	original := append([]byte(nil), data...)
	text, err := (TesseractTeacherOCR{Executable: exe, TempDir: root, ScaleDivisor: divisor}).ExtractPNG(context.Background(), data)
	if err != nil {
		t.Fatal(err)
	}
	normalized := strings.Join(strings.Fields(text), "")
	t.Logf("synthetic fixture recognition: %s", normalized)
	if normalized != "研究生招生通知中文识别测试" {
		t.Fatal("real OCR exact-text acceptance failed")
	}
	if !bytes.Equal(original, data) {
		t.Fatal("OCR modified original")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal("OCR scratch file not removed")
	}
}

func TestOCRWorkingPNGBoundary(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 12, 8)))
	original := append([]byte(nil), b.Bytes()...)
	for _, divisor := range []int{1, 2, 3, 4} {
		out, err := ocrWorkingPNG(context.Background(), b.Bytes(), divisor)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(out))
		if err != nil || cfg.Width != 12/divisor || cfg.Height != 8/divisor {
			t.Fatal("wrong working dimensions")
		}
	}
	if !bytes.Equal(original, b.Bytes()) {
		t.Fatal("original changed")
	}
	if _, err := ocrWorkingPNG(context.Background(), b.Bytes(), 5); err == nil {
		t.Fatal("invalid divisor accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ocrWorkingPNG(ctx, b.Bytes(), 2); err == nil {
		t.Fatal("cancel ignored")
	}
}
