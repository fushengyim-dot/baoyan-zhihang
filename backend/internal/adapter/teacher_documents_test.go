package adapter

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"group-platform/internal/repository"
	"strings"
	"testing"
)

func syntheticDOCX(body string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("word/document.xml")
	w.Write([]byte(body))
	z.Close()
	return b.Bytes()
}

const docxStart = `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`
const docxEnd = `</w:body></w:document>`

func syntheticTextPDF() []byte {
	stream := "BT /F1 16 Tf 50 700 Td (Synthetic admission notice) Tj ET"
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>", fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream)}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	for i, obj := range objects {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 6\n0000000000 65535 f \n")
	for _, off := range offsets[1:] {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	return b.Bytes()
}
func TestTeacherDOCXNormalFailureBoundary(t *testing.T) {
	d := TeacherDocuments{}
	doc, err := d.ExtractDocument(context.Background(), "notice.docx", syntheticDOCX(docxStart+`<w:p><w:r><w:t>First paragraph</w:t></w:r></w:p><w:tbl><w:tr><w:tc><w:p><w:r><w:t>Table cell</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`+docxEnd))
	if err != nil || doc.Text != "First paragraph\nTable cell" || len(doc.Segments) != 2 || doc.Segments[1].Locator != "paragraph 2" {
		t.Fatalf("DOCX extraction: %#v %v", doc, err)
	}
	for _, data := range [][]byte{[]byte("not zip"), syntheticDOCX("<broken>"), syntheticDOCX(`<!DOCTYPE doc [<!ENTITY e SYSTEM "file:///private">]>` + docxStart + docxEnd), syntheticDOCX(docxStart + `<w:p><w:r><w:t>` + strings.Repeat("x", (1<<20)+1) + `</w:t></w:r></w:p>` + docxEnd)} {
		if _, err = d.ExtractDocument(context.Background(), "bad.docx", data); err == nil {
			t.Fatal("invalid DOCX accepted")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = d.ExtractDocument(ctx, "x.docx", syntheticDOCX(docxStart+docxEnd)); err == nil {
		t.Fatal("cancel ignored")
	}
}
func TestTeacherPDFRealText(t *testing.T) {
	pdf, err := NewTeacherPDF()
	if err != nil {
		t.Fatal(err)
	}
	defer pdf.Close()
	doc, err := (TeacherDocuments{PDF: pdf}).ExtractDocument(context.Background(), "notice.pdf", syntheticTextPDF())
	if err != nil || doc.Text != "Synthetic admission notice" || doc.PageCount != 1 || len(doc.Segments) != 1 || doc.Segments[0].Method != "text" {
		t.Fatalf("PDF extraction: %#v %v", doc, err)
	}
	if _, err = (TeacherDocuments{PDF: pdf}).ExtractDocument(context.Background(), "bad.pdf", []byte("%PDF-broken")); err != repository.ErrDocumentInvalid {
		t.Fatalf("malformed PDF: %v", err)
	}
}
