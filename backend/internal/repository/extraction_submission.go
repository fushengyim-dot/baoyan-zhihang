package repository

import (
	"context"
	"errors"
)

var ErrTeacherUploadConflict = errors.New("upload conflict")
var ErrExtractionForbidden = errors.New("teacher access denied")

type ExtractionTask struct {
	Document    TeacherOriginalReference
	State       string
	Attempts    int
	FailureCode string
}
type ExtractionSubmissionStore interface {
	ActiveTeacher(context.Context, string) (bool, error)
	FindTask(context.Context, string, string) (ExtractionTask, bool, error)
	Task(context.Context, string, string) (ExtractionTask, error)
	Enqueue(context.Context, TeacherOriginalReference) (string, error)
}
