package repository

import "context"

type ExtractionDisposition uint8

const (
	ExtractionDeferred ExtractionDisposition = iota
	ExtractionAcknowledge
	ExtractionReject
)

type ExtractionOutboxItem struct {
	TaskID, Token string
	Generation    uint64
}
type ExtractionOutbox interface {
	Recover(context.Context) error
	Next(context.Context) (ExtractionOutboxItem, bool, error)
	Mark(context.Context, ExtractionOutboxItem) error
}
type ExtractionPublisher interface {
	Publish(context.Context, []byte) error
}
