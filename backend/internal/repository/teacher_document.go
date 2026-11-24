package repository

import "errors"

var ErrDocumentInvalid = errors.New("invalid document")

type DocumentSegment struct {
	Locator string `json:"locator"`
	Text    string `json:"text"`
	Method  string `json:"method"`
}
type ExtractedDocument struct {
	Format    string
	PageCount int
	Text      string
	Segments  []DocumentSegment
}
