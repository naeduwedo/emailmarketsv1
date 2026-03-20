package parser

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type Document struct {
	Title   string
	Content string
	Meta    map[string]string
}

type Parser interface {
	Parse(file multipart.File, filename string) (*Document, error)
	SupportedExtensions() []string
}

type PlainTextParser struct{}

func (p *PlainTextParser) Parse(file multipart.File, filename string) (*Document, error) {
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	basename := filepath.Base(filename)
	ext := filepath.Ext(basename)
	title := strings.TrimSuffix(basename, ext)
	return &Document{
		Title:   title,
		Content: string(content),
		Meta:    map[string]string{"filename": filename},
	}, nil
}

func (p *PlainTextParser) SupportedExtensions() []string {
	return []string{".txt", ".md", ".csv", ".json", ".xml", ".html", ".htm", ".log"}
}

type PDFParser struct{}

func (p *PDFParser) Parse(file multipart.File, filename string) (*Document, error) {
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	basename := filepath.Base(filename)
	ext := filepath.Ext(basename)
	title := strings.TrimSuffix(basename, ext)
	return &Document{
		Title:   title,
		Content: extractTextFromPDF(content),
		Meta:    map[string]string{"filename": filename, "type": "pdf"},
	}, nil
}

func (p *PDFParser) SupportedExtensions() []string {
	return []string{".pdf"}
}

type DOCXParser struct{}

func (p *DOCXParser) Parse(file multipart.File, filename string) (*Document, error) {
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	text, err := extractTextFromDOCX(content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse docx: %w", err)
	}

	basename := filepath.Base(filename)
	ext := filepath.Ext(basename)
	title := strings.TrimSuffix(basename, ext)
	return &Document{
		Title:   title,
		Content: text,
		Meta:    map[string]string{"filename": filename, "type": "docx"},
	}, nil
}

func (p *DOCXParser) SupportedExtensions() []string {
	return []string{".docx"}
}

type ParserManager struct {
	parsers []Parser
}

func NewParserManager() *ParserManager {
	pm := &ParserManager{
		parsers: []Parser{
			&PlainTextParser{},
			&DOCXParser{},
		},
	}
	if hasPDFSupport() {
		pm.parsers = append(pm.parsers, &PDFParser{})
	}
	return pm
}

func (pm *ParserManager) Parse(file multipart.File, filename string) (*Document, error) {
	ext := strings.ToLower(filepath.Ext(filename))

	for _, parser := range pm.parsers {
		for _, supportedExt := range parser.SupportedExtensions() {
			if ext == supportedExt {
				return parser.Parse(file, filename)
			}
		}
	}

	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	basename := filepath.Base(filename)
	ext2 := filepath.Ext(basename)
	title := strings.TrimSuffix(basename, ext2)
	return &Document{
		Title:   title,
		Content: string(content),
		Meta:    map[string]string{"filename": filename, "type": "unknown"},
	}, nil
}

func (pm *ParserManager) SupportedFileExtensions() []string {
	exts := make([]string, 0)
	seen := make(map[string]bool)
	for _, parser := range pm.parsers {
		for _, ext := range parser.SupportedExtensions() {
			if !seen[ext] {
				exts = append(exts, ext)
				seen[ext] = true
			}
		}
	}
	return exts
}

func extractTextFromPDF(data []byte) string {
	text := &strings.Builder{}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) > 0 && isPrintable(trimmed) {
			text.WriteString(trimmed)
			text.WriteString("\n")
		}
	}
	if text.Len() == 0 {
		return "[PDF content - requires PDF parsing library for full extraction]"
	}
	return text.String()
}

func extractTextFromDOCX(data []byte) (string, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}

	var content strings.Builder
	for _, f := range reader.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			contentBytes, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return "", err
			}
			content.WriteString(extractTextFromXML(string(contentBytes)))
			break
		}
	}
	return content.String(), nil
}

func extractTextFromXML(xml string) string {
	var result strings.Builder
	inTag := false
	var tagContent strings.Builder

	for i := 0; i < len(xml); i++ {
		c := xml[i]
		if c == '<' {
			inTag = true
			if tagContent.Len() > 0 {
				text := strings.TrimSpace(tagContent.String())
				if text != "" {
					result.WriteString(text)
					result.WriteString(" ")
				}
				tagContent.Reset()
			}
		} else if c == '>' {
			inTag = false
		} else if !inTag {
			tagContent.WriteByte(c)
		}
	}
	return strings.TrimSpace(result.String())
}

func isPrintable(s string) bool {
	printable := 0
	for _, r := range s {
		if r >= 32 && r < 127 {
			printable++
		}
	}
	return float64(printable)/float64(len(s)) > 0.8
}

func hasPDFSupport() bool {
	return false
}

func ParseUploadedFiles(files []*multipart.FileHeader) ([]*Document, []string, error) {
	pm := NewParserManager()
	documents := make([]*Document, 0, len(files))
	errors := make([]string, 0)

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			errors = append(errors, fmt.Sprintf("failed to open %s: %w", fileHeader.Filename, err))
			continue
		}

		doc, err := pm.Parse(file, fileHeader.Filename)
		file.Close()

		if err != nil {
			errors = append(errors, fmt.Sprintf("failed to parse %s: %w", fileHeader.Filename, err))
			continue
		}

		if doc.Content == "" {
			errors = append(errors, fmt.Sprintf("%s: no content extracted", fileHeader.Filename))
			continue
		}

		documents = append(documents, doc)
	}

	return documents, errors, nil
}

func CreateKBContentFromDocuments(docs []*Document) string {
	var content strings.Builder
	for i, doc := range docs {
		content.WriteString(fmt.Sprintf("=== Document %d: %s ===\n\n", i+1, doc.Title))
		content.WriteString(doc.Content)
		content.WriteString("\n\n")
	}
	return content.String()
}

func GetAllowedExtensions() []string {
	return []string{
		".txt", ".md", ".csv", ".json", ".xml", ".html", ".htm", ".log",
		".docx",
	}
}

func GetMimeTypes() map[string]string {
	return map[string]string{
		".txt":  "text/plain",
		".md":   "text/markdown",
		".csv":  "text/csv",
		".json": "application/json",
		".xml":  "application/xml",
		".html": "text/html",
		".htm":  "text/html",
		".log":  "text/plain",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".pdf":  "application/pdf",
	}
}

func escapeQuotedPrintableHeader(header string) string {
	return "attachment; filename=\"" + escapeRfc2231(header) + "\"; filename*=UTF-8''" + escapeRfc2231(header)
}

func escapeRfc2231(value string) string {
	var buf bytes.Buffer
	for _, r := range value {
		switch {
		case r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			buf.WriteRune(r)
		default:
			buf.WriteString(fmt.Sprintf("%%%X", r))
		}
	}
	return buf.String()
}

func getFileHeader(filename string) textproto.MIMEHeader {
	return textproto.MIMEHeader{
		"Content-Disposition": []string{escapeQuotedPrintableHeader(filename)},
	}
}

func GenerateDocID() string {
	return fmt.Sprintf("doc_%s", uuid.New().String())
}
