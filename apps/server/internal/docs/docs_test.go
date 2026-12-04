package docs

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func docx(t *testing.T, paragraphs ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	var body strings.Builder
	for _, p := range paragraphs {
		body.WriteString("<w:p><w:r><w:t>" + p + "</w:t></w:r></w:p>")
	}
	fmt.Fprintf(w, `<?xml version="1.0"?><w:document xmlns:w="x"><w:body>%s</w:body></w:document>`, body.String())
	zw.Close()
	return buf.Bytes()
}

func pdfWith(text string) []byte {
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 200] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		"",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	stream := fmt.Sprintf("BT /F1 14 Tf 20 100 Td (%s) Tj ET", text)
	objects[3] = fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream)
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, o := range objects {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return b.Bytes()
}

func TestExtractText(t *testing.T) {
	kind, pages, err := Extract("notes.md", []byte("\xef\xbb\xbf# Title\n\nhello"))
	if err != nil || kind != "text" || len(pages) != 1 || !strings.HasPrefix(pages[0].Text, "# Title") {
		t.Fatalf("kind=%q pages=%+v err=%v", kind, pages, err)
	}
}

func TestExtractRejectsBadFiles(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want error
	}{
		{"empty.txt", nil, ErrEmptyFile},
		{"photo.png", []byte("x"), ErrImage},
		{"tool.exe", []byte("x"), ErrUnsupported},
		{"binary.txt", []byte{0, 1, 2, 3}, ErrNotText},
		{"blank.txt", []byte("   \n  "), ErrNoText},
		{"broken.pdf", []byte("not a pdf"), ErrPDF},
		{"broken.docx", []byte("not a zip"), ErrDocx},
	}
	for _, c := range cases {
		if _, _, err := Extract(c.name, c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
		if _, _, err := Extract(c.name, c.data); err != nil && !IsUserError(err) {
			t.Errorf("%s: %v is not shown to the user", c.name, err)
		}
	}
	if _, _, err := Extract("big.txt", make([]byte, MaxFileBytes+1)); !errors.Is(err, ErrTooBig) {
		t.Errorf("big file: %v", err)
	}
}

func TestExtractDOCX(t *testing.T) {
	kind, pages, err := Extract("report.docx", docx(t, "First paragraph", "Second paragraph"))
	if err != nil || kind != "docx" {
		t.Fatalf("kind=%q err=%v", kind, err)
	}
	if !strings.Contains(pages[0].Text, "First paragraph") || !strings.Contains(pages[0].Text, "Second paragraph") {
		t.Fatalf("text = %q", pages[0].Text)
	}
}

func TestExtractPDF(t *testing.T) {
	kind, pages, err := Extract("paper.pdf", pdfWith("Quarterly revenue grew"))
	if err != nil || kind != "pdf" {
		t.Fatalf("kind=%q err=%v", kind, err)
	}
	if pages[0].Number != 1 || !strings.Contains(pages[0].Text, "Quarterly revenue grew") {
		t.Fatalf("pages = %+v", pages)
	}
}

func TestChunkKeepsPagesAndOverlap(t *testing.T) {
	long := strings.Repeat("This is a sentence about something. ", 100)
	pieces := Chunk([]Page{{Number: 1, Text: "short page"}, {Number: 2, Text: long}})
	if pieces[0].Page != 1 || pieces[0].Text != "short page" {
		t.Fatalf("first = %+v", pieces[0])
	}
	if len(pieces) < 4 {
		t.Fatalf("expected the long page to be split, got %d pieces", len(pieces))
	}
	for _, p := range pieces[1:] {
		if p.Page != 2 || len([]rune(p.Text)) > chunkSize {
			t.Fatalf("bad piece: page=%d len=%d", p.Page, len([]rune(p.Text)))
		}
	}
	if !strings.Contains(pieces[1].Text[len(pieces[1].Text)-40:], "sentence") {
		t.Fatalf("piece should end near a sentence boundary: %q", pieces[1].Text[len(pieces[1].Text)-40:])
	}
}

func TestCosineAndKeywordScore(t *testing.T) {
	if got := cosine([]float32{1, 0}, []float32{1, 0}); got < 0.999 {
		t.Fatalf("same vector = %v", got)
	}
	if got := cosine([]float32{1, 0}, []float32{0, 1}); got != 0 {
		t.Fatalf("orthogonal = %v", got)
	}
	if cosine(nil, nil) != 0 || cosine([]float32{1}, []float32{1, 2}) != 0 {
		t.Fatal("mismatched vectors must score zero")
	}
	if keywordScore("revenue growth", "Revenue growth was strong; revenue up") <= keywordScore("revenue growth", "nothing relevant") {
		t.Fatal("keyword score does not rank the relevant text higher")
	}
}
