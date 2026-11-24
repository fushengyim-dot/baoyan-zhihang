package adapter

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// TesseractTeacherOCR invokes the explicitly configured real executable without a shell.
type TesseractTeacherOCR struct {
	Executable, TempDir string
	ScaleDivisor        int
}
type limitedOCRBuffer struct{ bytes.Buffer }

func (b *limitedOCRBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 1<<20 {
		return 0, errors.New("OCR output too large")
	}
	return b.Buffer.Write(p)
}
func (o TesseractTeacherOCR) ExtractPNG(ctx context.Context, data []byte) (string, error) {
	if !filepath.IsAbs(o.Executable) || !filepath.IsAbs(o.TempDir) {
		return "", errors.New("OCR unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var err error
	data, err = ocrWorkingPNG(ctx, data, o.ScaleDivisor)
	if err != nil {
		return "", errors.New("OCR input unavailable")
	}
	f, err := os.CreateTemp(o.TempDir, "ocr-*.png")
	if err != nil {
		return "", errors.New("OCR unavailable")
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return "", errors.New("OCR unavailable")
	}
	if err = f.Close(); err != nil {
		return "", errors.New("OCR unavailable")
	}
	cmd := exec.CommandContext(ctx, o.Executable, f.Name(), "stdout", "-l", "chi_sim", "--psm", "6")
	var out limitedOCRBuffer
	cmd.Stdout = &out
	cmd.WaitDelay = time.Second
	if err = cmd.Run(); err != nil {
		return "", errors.New("OCR unavailable")
	}
	return out.String(), nil
}

func ocrWorkingPNG(ctx context.Context, data []byte, divisor int) ([]byte, error) {
	if divisor == 0 || divisor == 1 {
		return data, nil
	}
	if divisor < 1 || divisor > 4 {
		return nil, errors.New("invalid OCR divisor")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < divisor || cfg.Height < divisor || int64(cfg.Width)*int64(cfg.Height) > 25000000 {
		return nil, errors.New("invalid OCR image")
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	bounds := src.Bounds()
	out := image.NewGray(image.Rect(0, 0, bounds.Dx()/divisor, bounds.Dy()/divisor))
	for y := 0; y < out.Bounds().Dy(); y++ {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		for x := 0; x < out.Bounds().Dx(); x++ {
			var sum uint32
			for yy := 0; yy < divisor; yy++ {
				for xx := 0; xx < divisor; xx++ {
					r, g, b, a := src.At(bounds.Min.X+x*divisor+xx, bounds.Min.Y+y*divisor+yy).RGBA()
					sum += (r+g+b)/3 + (65535 - a)
				}
			}
			out.SetGray(x, y, color.Gray{Y: uint8(sum / uint32(divisor*divisor) / 257)})
		}
	}
	var result bytes.Buffer
	if err = png.Encode(&result, out); err != nil {
		return nil, err
	}
	return result.Bytes(), nil
}
