package repository

import (
	"errors"
	"time"
)

var ErrOriginalCommitUnknown = errors.New("original reference commit outcome unknown")
var ErrTeacherUploadNotFound = errors.New("upload not found")

// TeacherOriginalReference holds the validated upload and extraction metadata.
type TeacherOriginalReference struct {
	ReviewStatus                                                                string
	ID, Title, Institution, OfficialURL, DiscoveryURL, FileName, Format         string
	SHA256, TeacherID, IdempotencyKey, RequestHash, ExtractedText, PassagesJSON string
	SizeBytes                                                                   int64
	PageCount                                                                   int
	SubmittedAt                                                                 time.Time
}
