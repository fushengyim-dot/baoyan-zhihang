package adapter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	pdfium "github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"group-platform/internal/repository"
	"image/png"
	"strings"
	"time"
)

type TeacherPDF struct{ pool pdfium.Pool }

func NewTeacherPDF() (*TeacherPDF, error) {
	pool, err := webassembly.Init(webassembly.Config{MinIdle: 1, MaxIdle: 1, MaxTotal: 1})
	if err != nil {
		return nil, errors.New("PDF unavailable")
	}
	return &TeacherPDF{pool: pool}, nil
}
func (p *TeacherPDF) Close() error { return p.pool.Close() }
func (p *TeacherPDF) ExtractPDF(ctx context.Context, data []byte, ocr documentOCR) (repository.ExtractedDocument, error) {
	result := repository.ExtractedDocument{Format: "pdf"}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	instance, err := p.pool.GetInstance(time.Second)
	if err != nil {
		return result, errors.New("PDF busy")
	}
	defer instance.Close()
	doc, err := instance.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		return result, repository.ErrDocumentInvalid
	}
	defer instance.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})
	count, err := instance.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil || count.PageCount < 1 || count.PageCount > 200 {
		return result, repository.ErrDocumentInvalid
	}
	result.PageCount = count.PageCount
	var all strings.Builder
	for index := 0; index < count.PageCount; index++ {
		if err = ctx.Err(); err != nil {
			return result, err
		}
		page := requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: index}}
		extracted, err := instance.GetPageText(&requests.GetPageText{Page: page})
		if err != nil {
			return result, errors.New("PDF extraction failed")
		}
		text, method := strings.TrimSpace(extracted.Text), "text"
		if text == "" {
			if ocr == nil {
				return result, errors.New("OCR unavailable")
			}
			rendered, err := instance.RenderPageInPixels(&requests.RenderPageInPixels{Page: page, Width: 2600, Height: 2600})
			if err != nil {
				return result, errors.New("PDF render failed")
			}
			var image bytes.Buffer
			err = png.Encode(&image, rendered.Result.Image)
			rendered.Cleanup()
			if err != nil {
				return result, errors.New("PDF render failed")
			}
			text, err = ocr.ExtractPNG(ctx, image.Bytes())
			if err != nil {
				return result, err
			}
			text = strings.TrimSpace(text)
			method = "ocr"
		}
		if text == "" {
			return result, repository.ErrDocumentInvalid
		}
		if all.Len() > 0 {
			all.WriteByte('\n')
		}
		all.WriteString(text)
		if all.Len() > 1<<20 {
			return result, repository.ErrDocumentInvalid
		}
		result.Segments = append(result.Segments, repository.DocumentSegment{Locator: fmt.Sprintf("page %d", index+1), Text: text, Method: method})
	}
	result.Text = all.String()
	return result, ctx.Err()
}
