package service

import (
	"context"
	"encoding/json"
	"group-platform/internal/repository"
)

// RelayOne never holds a database transaction while publishing to the broker.
func RelayExtractionOne(ctx context.Context, store repository.ExtractionOutbox, publisher repository.ExtractionPublisher) (bool, error) {
	if store == nil || publisher == nil {
		return false, ErrExtractionWorkerUnavailable
	}
	item, ok, err := store.Next(ctx)
	if err != nil {
		return false, ErrExtractionWorkerUnavailable
	}
	if !ok {
		return false, nil
	}
	if !canonicalExtractionID(item.TaskID) || item.Token == "" || item.Generation == 0 {
		return false, ErrExtractionWorkerUnavailable
	}
	body, _ := json.Marshal(extractionMessage{Version: 1, TaskID: item.TaskID})
	if publisher.Publish(ctx, body) != nil {
		return false, ErrExtractionWorkerUnavailable
	}
	if store.Mark(ctx, item) != nil {
		return false, ErrExtractionWorkerUnavailable
	}
	return true, nil
}
