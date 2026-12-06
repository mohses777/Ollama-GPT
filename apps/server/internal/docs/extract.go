package docs

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

const (
	MaxFileBytes  = 90 << 20
	MaxTableBytes = 200 << 20
	maxPDFPages   = 2000
	maxTextBytes  = 60 << 20
)

type Page struct {
	Number int
	Text   string
}

var (
	ErrEmptyFile   = errors.New("This file is empty.")
	ErrTooBig      = errors.New("This file is too large (limits: 90 MB, 200 MB for CSV and TSV, 2 GB for SEG-Y).")
	ErrNoText      = errors.New("No readable text was found in this file. Scanned documents need OCR, which is not supported yet.")
	ErrNotText     = errors.New("This file does not look like text.")
	ErrImage       = errors.New("Images are not supported yet. The current model reads text only.")
	ErrPDF         = errors.New("This PDF could not be read. It may be damaged or password protected.")
	ErrDocx        = errors.New("This Word file could not be read.")
	ErrUnsupported = errors.New("This file type is not supported. Use PDF, Word (.docx), SEG-Y (.sgy), or a text, code, CSV, JSON or Markdown file.")
)

var textExtensions = map[string]bool{
	".txt": true, ".md": true, ".markdown": true, ".csv": true, ".tsv": true, ".json": true, ".jsonl": true,
	".yaml": true, ".yml": true, ".xml": true, ".html": true, ".htm": true, ".log": true, ".ini": true,
	".toml": true, ".sql": true, ".py": true, ".js": true, ".mjs": true, ".ts": true, ".tsx": true, ".jsx": true,
	".go": true, ".rs": true, ".java": true, ".c": true, ".h": true, ".cpp": true, ".hpp": true, ".cs": true,
	".css": true, ".sh": true, ".ps1": true, ".bat": true, ".rb": true, ".php": true, ".kt": true, ".swift": true,
	".r": true, ".tex": true, ".rst": true, ".env": true, ".cfg": true, ".conf": true,
}

var imageExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".bmp": true, ".svgz": true, ".heic": true,
}

func MaxBytesFor(name string) int {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".csv", ".tsv":
		return MaxTableBytes
	}
	return MaxFileBytes
}

func Extract(name string, data []byte) (kind string, pages []Page, err error) {
	if len(data) == 0 {
		return "", nil, ErrEmptyFile
	}
	if len(data) > MaxBytesFor(name) {
		return "", nil, ErrTooBig
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch {
	case ext == ".pdf":
		kind = "pdf"
		pages, err = extractPDF(data)
	case ext == ".docx":
		kind = "docx"
		pages, err = extractDOCX(data)
	case imageExtensions[ext]:
		return "", nil, ErrImage
	case textExtensions[ext]:
		kind = "text"
		pages, err = extractText(data)
	default:
		return "", nil, ErrUnsupported
	}
	if err != nil {
		return "", nil, err
	}
	for _, p := range pages {
		if strings.TrimSpace(p.Text) != "" {
			return kind, pages, nil
		}
	}
	return "", nil, ErrNoText
}

func extractText(data []byte) ([]Page, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if len(data) > maxTextBytes {
		data = data[:maxTextBytes]
	}
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return nil, ErrNotText
	}
	return []Page{{Number: 0, Text: string(data)}}, nil
}

func extractPDF(data []byte) (pages []Page, err error) {
	defer func() {
		if r := recover(); r != nil {
			pages, err = nil, ErrPDF
		}
	}()
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, ErrPDF
	}
	count := reader.NumPage()
	if count > maxPDFPages {
		count = maxPDFPages
	}
	for i := 1; i <= count; i++ {
		text, err := reader.Page(i).GetPlainText(nil)
		if err != nil {
			continue
		}
		pages = append(pages, Page{Number: i, Text: text})
	}
	return pages, nil
}

func extractDOCX(data []byte) ([]Page, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, ErrDocx
	}
	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, ErrDocx
		}
		defer rc.Close()
		text, err := docxText(io.LimitReader(rc, maxTextBytes))
		if err != nil {
			return nil, ErrDocx
		}
		return []Page{{Number: 0, Text: text}}, nil
	}
	return nil, ErrDocx
}

func docxText(r io.Reader) (string, error) {
	dec := xml.NewDecoder(r)
	var out strings.Builder
	inText := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "t":
				inText = true
			case "tab":
				out.WriteByte('\t')
			case "br":
				out.WriteByte('\n')
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				out.WriteString("\n\n")
			}
		case xml.CharData:
			if inText {
				out.Write(t)
			}
		}
	}
	return out.String(), nil
}

func IsUserError(err error) bool {
	for _, e := range []error{ErrEmptyFile, ErrTooBig, ErrTooBigSeismic, ErrSegy, ErrNoText, ErrNotText, ErrImage, ErrPDF, ErrDocx, ErrUnsupported} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}
