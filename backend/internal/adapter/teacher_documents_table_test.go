package adapter

import (
	"archive/zip"
	"bytes"
	"context"
	"group-platform/internal/repository"
	"strings"
	"testing"
)

func syntheticXLSX(sheet string, shared string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("xl/worksheets/sheet1.xml")
	w.Write([]byte(sheet))
	if shared != "" {
		s, _ := z.Create("xl/sharedStrings.xml")
		s.Write([]byte(shared))
	}
	z.Close()
	return b.Bytes()
}

const xlsxPrefix = `<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`
const xlsxSuffix = `</sheetData></worksheet>`

func TestTeacherXLSXRealRows(t *testing.T) {
	shared := `<?xml version="1.0" encoding="UTF-8"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><si><t>参营/优营</t></si><si><t>最终去向</t></si><si><t>湖南大学</t></si></sst>`
	sheet := xlsxPrefix +
		`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>` +
		`<row r="2"><c r="A2"><v>1</v></c><c r="B2" t="s"><v>2</v></c></row>` +
		xlsxSuffix
	doc, err := (TeacherDocuments{}).ExtractDocument(context.Background(), "cases.xlsx", syntheticXLSX(sheet, shared))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Format != "xlsx" || doc.PageCount != 1 {
		t.Fatalf("unexpected metadata: %#v", doc)
	}
	want := "参营/优营\t最终去向\n1\t湖南大学"
	if doc.Text != want {
		t.Fatalf("text = %q, want %q", doc.Text, want)
	}
	if len(doc.Segments) != 2 || doc.Segments[1].Locator != "row 2" {
		t.Fatalf("segments = %#v", doc.Segments)
	}
}

func TestTeacherXLSXMalformed(t *testing.T) {
	cases := map[string][]byte{
		"missing sheet": syntheticXLSX("", ""),
		"broken row":    syntheticXLSX(xlsxPrefix+`<row><c t="s"><v>9</v></c></row>`+xlsxSuffix, ""),
		"not zip":       []byte("PK not really a workbook"),
	}
	for name, data := range cases {
		if _, err := (TeacherDocuments{}).ExtractDocument(context.Background(), "bad.xlsx", data); err != repository.ErrDocumentInvalid {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
}

func TestTeacherPlainTextFormats(t *testing.T) {
	md := []byte("# 升学经验\n\n- 绩点 3.8\n- 六级 580\n")
	doc, err := (TeacherDocuments{}).ExtractDocument(context.Background(), "notes.md", md)
	if err != nil || doc.Format != "md" || doc.PageCount != 1 || !strings.Contains(doc.Text, "六级 580") {
		t.Fatalf("markdown: %#v %v", doc, err)
	}
	// CSV is refused on purpose: the plain-text reader slices the file, so a
	// table row could be cut in half and answer a question with garbage.
	if _, err = (TeacherDocuments{}).ExtractDocument(context.Background(), "list.csv", []byte("姓名,去向\r\n张三,同济大学\r\n")); err != repository.ErrDocumentInvalid {
		t.Fatalf("csv must be refused: %v", err)
	}
	if _, err = (TeacherDocuments{}).ExtractDocument(context.Background(), "bad.txt", []byte{0xff, 0xfe, 0x00}); err != repository.ErrDocumentInvalid {
		t.Fatalf("invalid utf8: %v", err)
	}
}
