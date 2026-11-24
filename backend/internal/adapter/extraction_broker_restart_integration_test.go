package adapter

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestRealRabbitRestartRedeliversUnackedPersistentMessage(t *testing.T) {
	if os.Getenv("EXTRACTION_REAL_ISOLATED") != "1" || os.Getenv("EXTRACTION_REAL_BROKER_RESTART") != "1" {
		t.Skip("requires the explicitly isolated RabbitMQ restart acceptance")
	}
	address := os.Getenv("EXTRACTION_REAL_AMQP_URL")
	containerID := os.Getenv("RABBITMQ_TEST_CONTAINER_ID")
	if address == "" || !regexp.MustCompile(`^[0-9a-f]{12,64}$`).MatchString(containerID) {
		t.Fatal("explicit isolated RabbitMQ address and container ID are required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	image, err := dockerTestOutput(ctx, "inspect", "--format={{.Config.Image}}", containerID)
	if err != nil || strings.TrimSpace(image) != "rabbitmq:4.4.0" {
		t.Fatal("restart target is not the isolated RabbitMQ 4.4.0 service")
	}
	running, err := dockerTestOutput(ctx, "inspect", "--format={{.State.Running}}", containerID)
	if err != nil || strings.TrimSpace(running) != "true" {
		t.Fatal("isolated RabbitMQ service is not running before restart")
	}
	startedBefore, err := dockerTestOutput(ctx, "inspect", "--format={{.State.StartedAt}}", containerID)
	if err != nil {
		t.Fatal("isolated RabbitMQ start time unavailable")
	}
	queue := "course-broker-restart-" + extractionToken()[:20]
	publisher, err := OpenExtractionRabbit(ctx, address, queue)
	if err != nil {
		t.Fatal("isolated RabbitMQ publisher unavailable")
	}
	body := []byte(fmt.Sprintf(`{"test_id":"%s","kind":"restart-redelivery"}`, extractionToken()))
	if err = publisher.Publish(ctx, body); err != nil {
		publisher.Close()
		t.Fatal("persistent message publisher confirmation failed")
	}
	publisher.Close()

	firstConn, firstChannel, firstMessages := openRestartTestConsumer(ctx, t, address, queue)
	defer closeRestartTestConsumer(firstConn, firstChannel)
	first := awaitRestartTestDelivery(ctx, t, firstMessages)
	if first.Redelivered || !bytes.Equal(first.Body, body) {
		t.Fatal("initial persistent delivery did not match the published message")
	}

	if _, err = dockerTestOutput(ctx, "restart", "--time", "10", containerID); err != nil {
		t.Fatal("isolated RabbitMQ container restart failed")
	}
	readyDeadline := time.Now().Add(20 * time.Second)
	for {
		if _, err = dockerTestOutput(ctx, "exec", containerID, "rabbitmq-diagnostics", "-q", "ping"); err == nil {
			break
		}
		if time.Now().After(readyDeadline) {
			t.Fatal("isolated RabbitMQ did not become ready after restart")
		}
		select {
		case <-ctx.Done():
			t.Fatal("RabbitMQ restart exceeded the test deadline")
		case <-time.After(250 * time.Millisecond):
		}
	}
	startedAfter, err := dockerTestOutput(ctx, "inspect", "--format={{.State.StartedAt}}", containerID)
	if err != nil || strings.TrimSpace(startedAfter) == strings.TrimSpace(startedBefore) {
		t.Fatal("RabbitMQ service start time did not change; restart was not proven")
	}

	var secondConn *amqp.Connection
	var secondChannel *amqp.Channel
	var secondMessages <-chan amqp.Delivery
	amqpReadyDeadline := time.Now().Add(15 * time.Second)
	for {
		secondConn, secondChannel, secondMessages, err = tryOpenRestartTestConsumer(ctx, address, queue)
		if err == nil {
			break
		}
		if time.Now().After(amqpReadyDeadline) {
			t.Fatal("RabbitMQ AMQP listener did not accept a connection after restart")
		}
		select {
		case <-ctx.Done():
			t.Fatal("RabbitMQ reconnect exceeded the test deadline")
		case <-time.After(250 * time.Millisecond):
		}
	}
	defer closeRestartTestConsumer(secondConn, secondChannel)
	redelivered := awaitRestartTestDelivery(ctx, t, secondMessages)
	if !redelivered.Redelivered || !bytes.Equal(redelivered.Body, body) {
		t.Fatal("unacknowledged persistent message was not redelivered intact after broker restart")
	}
	if err = redelivered.Ack(false); err != nil {
		t.Fatal("redelivered message acknowledgement failed")
	}
	if _, err = secondChannel.QueueDelete(queue, false, false, false); err != nil {
		t.Fatal("synthetic restart queue cleanup failed")
	}
	t.Log("confirmed persistent delivery survived the verified RabbitMQ restart and was acknowledged once")
}

func openRestartTestConsumer(ctx context.Context, t *testing.T, address, queue string) (*amqp.Connection, *amqp.Channel, <-chan amqp.Delivery) {
	t.Helper()
	conn, channel, messages, err := tryOpenRestartTestConsumer(ctx, address, queue)
	if err != nil {
		t.Fatal("isolated RabbitMQ consumer connection failed")
	}
	return conn, channel, messages
}

func tryOpenRestartTestConsumer(ctx context.Context, address, queue string) (*amqp.Connection, *amqp.Channel, <-chan amqp.Delivery, error) {
	conn, err := amqp.DialConfig(address, amqp.Config{Dial: func(network, addr string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, network, addr)
	}})
	if err != nil {
		return nil, nil, nil, err
	}
	channel, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, nil, nil, err
	}
	if _, err = channel.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return nil, nil, nil, err
	}
	if err = channel.Qos(1, 0, false); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return nil, nil, nil, err
	}
	messages, err := channel.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return nil, nil, nil, err
	}
	return conn, channel, messages, nil
}

func awaitRestartTestDelivery(ctx context.Context, t *testing.T, messages <-chan amqp.Delivery) amqp.Delivery {
	t.Helper()
	select {
	case delivery, ok := <-messages:
		if !ok {
			t.Fatal("RabbitMQ consumer delivery stream closed")
		}
		return delivery
	case <-ctx.Done():
		t.Fatal("RabbitMQ message delivery timed out")
	}
	return amqp.Delivery{}
}

func closeRestartTestConsumer(conn *amqp.Connection, channel *amqp.Channel) {
	if channel != nil {
		_ = channel.Close()
	}
	if conn != nil {
		_ = conn.Close()
	}
}

func dockerTestOutput(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("isolated container operation failed")
	}
	return string(output), nil
}
