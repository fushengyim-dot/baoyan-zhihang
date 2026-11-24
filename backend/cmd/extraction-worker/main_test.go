package main

import (
	"context"
	"errors"
	"group-platform/internal/repository"
	"testing"
	"time"
)

type sessionBrokerTest struct {
	fail   bool
	closed chan struct{}
}

func (b *sessionBrokerTest) Publish(context.Context, []byte) error { return nil }
func (b *sessionBrokerTest) Consume(ctx context.Context, _ func(context.Context, []byte) (repository.ExtractionDisposition, error)) error {
	if b.fail {
		return errors.New("connection closed")
	}
	<-ctx.Done()
	return nil
}
func (b *sessionBrokerTest) Close() {
	select {
	case <-b.closed:
	default:
		close(b.closed)
	}
}

type sessionStoreTest struct{}

func (sessionStoreTest) Recover(context.Context) error { return nil }
func (sessionStoreTest) Next(context.Context) (repository.ExtractionOutboxItem, bool, error) {
	return repository.ExtractionOutboxItem{}, false, nil
}
func (sessionStoreTest) Mark(context.Context, repository.ExtractionOutboxItem) error { return nil }
func TestWorkerSessionCancellationAndBrokerFailure(t *testing.T) {
	for _, failure := range []bool{false, true} {
		t.Run(map[bool]string{false: "cancel", true: "broker-failure"}[failure], func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
			defer cancel()
			b := &sessionBrokerTest{fail: failure, closed: make(chan struct{})}
			done := make(chan error, 1)
			go func() {
				done <- runSession(ctx, sessionStoreTest{}, b, func(context.Context, []byte) (repository.ExtractionDisposition, error) {
					t.Error("unexpected extraction")
					return repository.ExtractionDeferred, nil
				})
			}()
			select {
			case err := <-done:
				if failure != (err != nil) {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("session shutdown hung")
			}
			select {
			case <-b.closed:
			default:
				t.Fatal("connection not closed")
			}
		})
	}
}
func TestWorkerRejectsProductionBeforeDependencies(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	if run() == nil {
		t.Fatal("production allowed")
	}
}
