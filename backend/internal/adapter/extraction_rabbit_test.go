package adapter

import (
	"context"
	"errors"
	amqp "github.com/rabbitmq/amqp091-go"
	"group-platform/internal/repository"
	"testing"
	"time"
)

func TestExtractionConfirmNormalFailureBoundary(t *testing.T) {
	for _, name := range []string{"ack", "nack", "wrong-sequence", "returned", "closed", "timeout"} {
		t.Run(name, func(t *testing.T) {
			confirms := make(chan amqp.Confirmation, 1)
			returns := make(chan amqp.Return, 1)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()
			switch name {
			case "closed":
				close(confirms)
			case "timeout":
			case "returned":
				returns <- amqp.Return{}
				confirms <- amqp.Confirmation{DeliveryTag: 7, Ack: true}
			default:
				seq := uint64(7)
				if name == "wrong-sequence" {
					seq = 6
				}
				confirms <- amqp.Confirmation{DeliveryTag: seq, Ack: name != "nack"}
			}
			err := waitExtractionConfirmation(ctx, 7, confirms, returns)
			if (name == "ack") != (err == nil) {
				t.Fatal(err)
			}
		})
	}
}

type extractionAckTest struct {
	ack, nack int
	err       error
	requeue   bool
}

func (a *extractionAckTest) Ack(uint64, bool) error { a.ack++; return a.err }
func (a *extractionAckTest) Nack(_ uint64, _ bool, requeue bool) error {
	a.nack++
	a.requeue = requeue
	return a.err
}
func (a *extractionAckTest) Reject(uint64, bool) error { return errors.New("unexpected reject") }
func TestExtractionSettlementFailureBoundary(t *testing.T) {
	for _, name := range []string{"ack", "reject", "defer", "work-error", "ack-error", "nack-error"} {
		t.Run(name, func(t *testing.T) {
			a := &extractionAckTest{}
			result := repository.ExtractionAcknowledge
			var workErr error
			if name == "reject" || name == "nack-error" {
				result = repository.ExtractionReject
			}
			if name == "defer" {
				result = repository.ExtractionDeferred
			}
			if name == "work-error" {
				workErr = errors.New("private")
			}
			if name == "ack-error" || name == "nack-error" {
				a.err = errors.New("broken")
			}
			err := settleExtractionDelivery(amqp.Delivery{Acknowledger: a, DeliveryTag: 1}, result, workErr)
			if (name == "ack" || name == "reject") != (err == nil) {
				t.Fatal(err)
			}
			if a.requeue {
				t.Fatal("immediate requeue")
			}
			if (name == "defer" || name == "work-error") && (a.ack != 0 || a.nack != 0) {
				t.Fatal("uncertain work acknowledged")
			}
		})
	}
}
