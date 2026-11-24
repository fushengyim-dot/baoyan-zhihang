package adapter

import (
	"context"
	"errors"
	amqp "github.com/rabbitmq/amqp091-go"
	"group-platform/internal/repository"
	"net"
	"sync"
	"time"
)

var errExtractionBroker = errors.New("extraction broker unavailable")

type deadlineWriter struct{ net.Conn }

func (c deadlineWriter) Write(b []byte) (int, error) {
	if err := c.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return 0, err
	}
	return c.Conn.Write(b)
}

type ExtractionRabbit struct {
	conn      *amqp.Connection
	queue     string
	mu        sync.Mutex
	publisher *amqp.Channel
	confirms  <-chan amqp.Confirmation
	returns   <-chan amqp.Return
	closed    bool
}

func OpenExtractionRabbit(ctx context.Context, address, queue string) (*ExtractionRabbit, error) {
	var wire net.Conn
	conn, err := amqp.DialConfig(address, amqp.Config{Heartbeat: 10 * time.Second, Dial: func(network, addr string) (net.Conn, error) {
		c, e := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, addr)
		if e != nil {
			return nil, e
		}
		wire = c
		if e = c.SetDeadline(time.Now().Add(10 * time.Second)); e != nil {
			c.Close()
			return nil, e
		}
		return deadlineWriter{c}, nil
	}})
	if err != nil {
		if wire != nil {
			wire.Close()
		}
		return nil, errExtractionBroker
	}

	r := &ExtractionRabbit{conn: conn, queue: queue}
	ch, err := conn.Channel()
	if err != nil {
		r.Close()
		return nil, errExtractionBroker
	}
	if _, err = ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		r.Close()
		return nil, errExtractionBroker
	}
	if err = ch.Confirm(false); err != nil {
		r.Close()
		return nil, errExtractionBroker
	}
	if err = wire.SetReadDeadline(time.Time{}); err != nil {
		r.Close()
		return nil, errExtractionBroker
	}
	r.publisher = ch
	r.confirms = ch.NotifyPublish(make(chan amqp.Confirmation, 1))
	r.returns = ch.NotifyReturn(make(chan amqp.Return, 1))
	return r, nil
}
func (r *ExtractionRabbit) Close() {
	if r != nil && r.conn != nil {
		_ = r.conn.CloseDeadline(time.Now().Add(time.Second))
	}
}

// waitExtractionConfirmation also rejects a basic.return delivered before its ack.
func waitExtractionConfirmation(ctx context.Context, seq uint64, confirms <-chan amqp.Confirmation, returns <-chan amqp.Return) error {
	select {
	case <-ctx.Done():
		return errExtractionBroker
	case <-returns:
		return errExtractionBroker
	case c, ok := <-confirms:
		if !ok || !c.Ack || c.DeliveryTag != seq {
			return errExtractionBroker
		}
		select {
		case <-returns:
			return errExtractionBroker
		default:
			return nil
		}
	}
}
func (r *ExtractionRabbit) Publish(ctx context.Context, body []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || r.publisher == nil || len(body) > 256 || ctx.Err() != nil {
		return errExtractionBroker
	}
	timed, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	seq := r.publisher.GetNextPublishSeqNo()
	err := r.publisher.PublishWithContext(timed, "", r.queue, true, false, amqp.Publishing{DeliveryMode: amqp.Persistent, ContentType: "application/json", Body: body})
	if err == nil {
		err = waitExtractionConfirmation(timed, seq, r.confirms, r.returns)
	}
	if err != nil {
		r.closed = true
		r.Close()
		return errExtractionBroker
	}
	return nil
}
func settleExtractionDelivery(d amqp.Delivery, result repository.ExtractionDisposition, workErr error) error {
	if workErr != nil {
		return errExtractionBroker
	}
	switch result {
	case repository.ExtractionAcknowledge:
		if d.Ack(false) == nil {
			return nil
		}
	case repository.ExtractionReject:
		if d.Nack(false, false) == nil {
			return nil
		}
	}
	return errExtractionBroker
}
func (r *ExtractionRabbit) Consume(ctx context.Context, handle func(context.Context, []byte) (repository.ExtractionDisposition, error)) error {
	ch, err := r.conn.Channel()
	if err != nil {
		return errors.New("consumer channel setup failed")
	}
	// Closing the session (rather than immediate NACK/requeue) applies reconnect backoff.
	defer r.Close()
	if err = ch.Qos(1, 0, false); err != nil {
		return errors.New("consumer quality-of-service setup failed")
	}
	messages, err := ch.ConsumeWithContext(ctx, r.queue, "", false, false, false, false, nil)
	if err != nil {
		return errors.New("consumer registration failed")
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-messages:
			if !ok {
				return errors.New("broker closed delivery stream")
			}
			result, e := handle(ctx, d.Body)
			if e != nil {
				return errors.New("task processing deferred")
			}
			if err = settleExtractionDelivery(d, result, nil); err != nil {
				return errors.New("delivery settlement failed")
			}
		}
	}
}
