package adapter

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"group-platform/internal/repository"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type documentOCR interface {
	ExtractPNG(context.Context, []byte) (string, error)
}
type documentPDF interface {
	ExtractPDF(context.Context, []byte, documentOCR) (repository.ExtractedDocument, error)
}
type TeacherDocuments struct {
	OCR documentOCR
	PDF documentPDF
}

func (d TeacherDocuments) ExtractDocument(ctx context.Context, name string, data []byte) (repository.ExtractedDocument, error) {
	invalid := repository.ErrDocumentInvalid
	if len(data) == 0 || len(data) > 25<<20 {
		return repository.ExtractedDocument{}, invalid
	}
	var result repository.ExtractedDocument
	var err error
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png":
		if d.OCR == nil {
			return result, errors.New("OCR unavailable")
		}
		result.Format = "png"
		result.PageCount = 1
		result.Text, err = d.OCR.ExtractPNG(ctx, data)
		result.Segments = []repository.DocumentSegment{{Locator: "page 1", Text: result.Text, Method: "ocr"}}
	case ".docx":
		result, err = extractTeacherDOCX(ctx, data)
	case ".pdf":
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return result, invalid
		}
		if d.PDF == nil {
			return result, errors.New("PDF unavailable")
		}
		result, err = d.PDF.ExtractPDF(ctx, data, d.OCR)
	default:
		return result, invalid
	}
	if err != nil {
		return repository.ExtractedDocument{}, err
	}
	if strings.TrimSpace(result.Text) == "" || len(result.Text) > 1<<20 || !utf8.ValidString(result.Text) {
		return repository.ExtractedDocument{}, invalid
	}
	return result, nil
}

func extractTeacherDOCX(ctx context.Context, data []byte) (repository.ExtractedDocument, error) {
	result := repository.ExtractedDocument{Format: "docx"}
	invalid := repository.ErrDocumentInvalid
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(archive.File) > 2048 {
		return result, invalid
	}
	var main *zip.File
	var total uint64
	for _, f := range archive.File {
		if f.UncompressedSize64 > 64<<20 || total > 64<<20-f.UncompressedSize64 {
			return result, invalid
		}
		total += f.UncompressedSize64
		if f.Name == "word/document.xml" {
			if main != nil {
				return result, invalid
			}
			main = f
		}
	}
	if main == nil || main.UncompressedSize64 > 8<<20 {
		return result, invalid
	}
	r, err := main.Open()
	if err != nil {
		return result, invalid
	}
	defer r.Close()
	dec := xml.NewDecoder(io.LimitReader(r, (8<<20)+1))
	const ns = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	var paragraph, all strings.Builder
	inText := false
	paragraphNo := 0
	rootSeen := false
	depth := 0
	body := false
	for {
		if err = ctx.Err(); err != nil {
			return result, err
		}
		token, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return result, invalid
		}
		switch t := token.(type) {
		case xml.Directive:
			return result, invalid
		case xml.StartElement:
			if depth == 0 && rootSeen {
				return result, invalid
			}
			depth++
			if !rootSeen {
				if t.Name.Space != ns || t.Name.Local != "document" {
					return result, invalid
				}
				rootSeen = true
			}
			if t.Name.Space != ns {
				continue
			}
			switch t.Name.Local {
			case "body":
				body = true
			case "p":
				if body {
					paragraph.Reset()
					paragraphNo++
				}
			case "t":
				inText = body
			case "tab":
				if body {
					paragraph.WriteByte('\t')
				}
			case "br":
				if body {
					paragraph.WriteByte('\n')
				}
			}
		case xml.CharData:
			if inText {
				paragraph.Write(t)
			}
		case xml.EndElement:
			depth--
			if t.Name.Space != ns {
				continue
			}
			switch t.Name.Local {
			case "t":
				inText = false
			case "body":
				body = false
			case "p":
				text := strings.TrimSpace(paragraph.String())
				if text != "" {
					if all.Len() > 0 {
						all.WriteByte('\n')
					}
					all.WriteString(text)
					result.Segments = append(result.Segments, repository.DocumentSegment{Locator: fmt.Sprintf("paragraph %d", paragraphNo), Text: text, Method: "text"})
				}
				paragraph.Reset()
			}
		}
		if all.Len()+paragraph.Len() > 1<<20 {
			return result, invalid
		}
	}
	if !rootSeen {
		return result, invalid
	}
	result.Text = all.String()
	return result, nil
}
