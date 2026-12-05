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
	"strconv"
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
	case ".xlsx":
		result, err = extractTeacherXLSX(ctx, data)
	case ".md", ".txt", ".csv":
		result, err = extractTeacherText(ctx, data, strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), "."))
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

const xlsxNamespace = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"

// extractTeacherText reads UTF-8 plain text deliverables (markdown, plain text, CSV).
func extractTeacherText(ctx context.Context, data []byte, format string) (repository.ExtractedDocument, error) {
	if err := ctx.Err(); err != nil {
		return repository.ExtractedDocument{}, err
	}
	raw := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(raw) {
		return repository.ExtractedDocument{}, repository.ErrDocumentInvalid
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	result := repository.ExtractedDocument{Format: format, PageCount: 1, Text: text}
	if strings.TrimSpace(text) != "" {
		result.Segments = []repository.DocumentSegment{{Locator: "document", Text: text, Method: "text"}}
	}
	return result, nil
}

// extractTeacherXLSX reads the first worksheet of an XLSX workbook and renders it as tab separated rows.
func extractTeacherXLSX(ctx context.Context, data []byte) (repository.ExtractedDocument, error) {
	invalid := repository.ErrDocumentInvalid
	result := repository.ExtractedDocument{Format: "xlsx"}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(archive.File) > 4096 {
		return result, invalid
	}
	var shared, sheet *zip.File
	var total uint64
	for _, f := range archive.File {
		if f.UncompressedSize64 > 32<<20 || total > 128<<20-f.UncompressedSize64 {
			return result, invalid
		}
		total += f.UncompressedSize64
		switch f.Name {
		case "xl/sharedStrings.xml":
			shared = f
		case "xl/worksheets/sheet1.xml":
			sheet = f
		}
	}
	if sheet == nil {
		return result, invalid
	}
	var table []string
	if shared != nil {
		if table, err = readXLSXSharedStrings(ctx, shared); err != nil {
			return result, invalid
		}
	}
	text, segments, err := readXLSXSheet(ctx, sheet, table)
	if err != nil {
		return result, invalid
	}
	result.PageCount = 1
	result.Text = text
	result.Segments = segments
	return result, nil
}

func readXLSXSharedStrings(ctx context.Context, f *zip.File) ([]string, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, repository.ErrDocumentInvalid
	}
	defer rc.Close()
	dec := xml.NewDecoder(io.LimitReader(rc, (16<<20)+1))
	var out []string
	var current strings.Builder
	inItem, inText := false, false
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		token, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, repository.ErrDocumentInvalid
		}
		switch t := token.(type) {
		case xml.Directive:
			return nil, repository.ErrDocumentInvalid
		case xml.StartElement:
			if t.Name.Local == "si" {
				inItem = true
				current.Reset()
			} else if t.Name.Local == "t" && inItem {
				inText = true
			}
		case xml.CharData:
			if inText {
				current.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "si":
				inItem = false
				out = append(out, current.String())
				if len(out) > 200000 {
					return nil, repository.ErrDocumentInvalid
				}
			}
		}
	}
	return out, nil
}

func readXLSXSheet(ctx context.Context, f *zip.File, shared []string) (string, []repository.DocumentSegment, error) {
	rc, err := f.Open()
	if err != nil {
		return "", nil, repository.ErrDocumentInvalid
	}
	defer rc.Close()
	dec := xml.NewDecoder(io.LimitReader(rc, (8<<20)+1))
	var all strings.Builder
	var segments []repository.DocumentSegment
	var cells []string
	var cell strings.Builder
	cellType := ""
	inCell, inValue := false, false
	rowNo := 0
	for {
		if err := ctx.Err(); err != nil {
			return "", nil, err
		}
		token, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return "", nil, repository.ErrDocumentInvalid
		}
		switch t := token.(type) {
		case xml.Directive:
			return "", nil, repository.ErrDocumentInvalid
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				cells = cells[:0]
			case "c":
				inCell = true
				cell.Reset()
				cellType = ""
				for _, a := range t.Attr {
					if a.Name.Local == "t" {
						cellType = a.Value
					}
				}
			case "v", "t":
				if inCell {
					inValue = true
				}
			}
		case xml.CharData:
			if inValue {
				cell.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v", "t":
				inValue = false
			case "c":
				if inCell {
					value := cell.String()
					if cellType == "s" {
						value = ""
						if index, convErr := strconv.Atoi(strings.TrimSpace(cell.String())); convErr == nil && index >= 0 && index < len(shared) {
							value = shared[index]
						}
					}
					cells = append(cells, strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", " "), "\n", " ")))
				}
				inCell = false
				cell.Reset()
			case "row":
				rowNo++
				line := strings.TrimRight(strings.Join(cells, "\t"), "\t")
				if strings.TrimSpace(line) == "" {
					continue
				}
				if all.Len() > 0 {
					all.WriteByte('\n')
				}
				all.WriteString(line)
				if len(segments) < 2000 {
					segments = append(segments, repository.DocumentSegment{Locator: fmt.Sprintf("row %d", rowNo), Text: line, Method: "text"})
				}
				if all.Len() > 1<<20 {
					return "", nil, repository.ErrDocumentInvalid
				}
			}
		}
	}
	return all.String(), segments, nil
}

func teacherUploadFormat(format string) bool {
	switch format {
	case "png", "pdf", "docx", "xlsx", "md", "txt", "csv":
		return true
	}
	return false
}
