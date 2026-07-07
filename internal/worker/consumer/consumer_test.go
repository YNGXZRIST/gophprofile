package consumer

import (
	"context"
	"errors"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestNewConsumer(t *testing.T) {
	avatar := &mockAvatarRepo{}
	s3 := &mockStorage{}
	br := &mockBroker{}
	log := testLogger()

	c := NewConsumer(Props{Avatar: avatar, Broker: br, S3: s3, Log: log})
	if c.avatar != avatar || c.s3 != s3 || c.broker != br || c.log != log {
		t.Fatalf("NewConsumer did not wire dependencies")
	}
}

func TestSubscribe_Ack(t *testing.T) {
	ack := &fakeAck{}
	ch := make(chan amqp.Delivery, 1)
	ch <- amqp.Delivery{Acknowledger: ack, DeliveryTag: 1, Body: []byte("payload")}
	close(ch)

	br := &mockBroker{consumeFn: func(queue string) (<-chan amqp.Delivery, error) {
		return ch, nil
	}}
	c := &Consumer{broker: br, log: testLogger()}

	handled := 0
	fn := func(ctx context.Context, body []byte) error {
		handled++
		return nil
	}
	c.subscribe(context.Background(), "q", fn)

	if handled != 1 {
		t.Errorf("handler called %d times, want 1", handled)
	}
	if ack.acks() != 1 {
		t.Errorf("Ack called %d times, want 1", ack.acks())
	}
	if ack.nacks() != 0 {
		t.Errorf("Nack called %d times, want 0", ack.nacks())
	}
}

func TestSubscribe_Nack(t *testing.T) {
	ack := &fakeAck{}
	ch := make(chan amqp.Delivery, 1)
	ch <- amqp.Delivery{Acknowledger: ack, DeliveryTag: 1, Body: []byte("payload")}
	close(ch)

	br := &mockBroker{consumeFn: func(queue string) (<-chan amqp.Delivery, error) {
		return ch, nil
	}}
	c := &Consumer{broker: br, log: testLogger()}

	fn := func(ctx context.Context, body []byte) error {
		return errors.New("handle failed")
	}
	c.subscribe(context.Background(), "q", fn)

	if ack.nacks() != 1 {
		t.Errorf("Nack called %d times, want 1", ack.nacks())
	}
	if ack.lastNackMulti != false || ack.lastNackRequeue != false {
		t.Errorf("Nack args = (%v,%v), want (false,false)", ack.lastNackMulti, ack.lastNackRequeue)
	}
	if ack.acks() != 0 {
		t.Errorf("Ack called %d times, want 0", ack.acks())
	}
}

func TestSubscribe_AckAndNackErrorsLogged(t *testing.T) {
	ackErr := &fakeAck{ackErr: errors.New("ack fail"), nackErr: errors.New("nack fail")}
	ch := make(chan amqp.Delivery, 2)
	ch <- amqp.Delivery{Acknowledger: ackErr, DeliveryTag: 1, Body: []byte("ok")}
	ch <- amqp.Delivery{Acknowledger: ackErr, DeliveryTag: 2, Body: []byte("bad")}
	close(ch)

	br := &mockBroker{consumeFn: func(queue string) (<-chan amqp.Delivery, error) {
		return ch, nil
	}}
	c := &Consumer{broker: br, log: testLogger()}

	fn := func(ctx context.Context, body []byte) error {
		if string(body) == "bad" {
			return errors.New("boom")
		}
		return nil
	}
	c.subscribe(context.Background(), "q", fn)

	if ackErr.acks() != 1 {
		t.Errorf("Ack called %d times, want 1", ackErr.acks())
	}
	if ackErr.nacks() != 1 {
		t.Errorf("Nack called %d times, want 1", ackErr.nacks())
	}
}

func TestSubscribe_ConsumeError(t *testing.T) {
	br := &mockBroker{consumeFn: func(queue string) (<-chan amqp.Delivery, error) {
		return nil, errors.New("consume failed")
	}}
	c := &Consumer{broker: br, log: testLogger()}

	called := false
	fn := func(ctx context.Context, body []byte) error {
		called = true
		return nil
	}
	c.subscribe(context.Background(), "q", fn)

	if called {
		t.Errorf("handler should not be called when Consume fails")
	}
}

func TestSubscribe_ContextCancel(t *testing.T) {
	ch := make(chan amqp.Delivery)
	br := &mockBroker{consumeFn: func(queue string) (<-chan amqp.Delivery, error) {
		return ch, nil
	}}
	c := &Consumer{broker: br, log: testLogger()}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		c.subscribe(ctx, "q", func(context.Context, []byte) error { return nil })
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatalf("subscribe did not return after context cancel")
	}
}

func TestRun(t *testing.T) {
	newClosedChan := func() <-chan amqp.Delivery {
		ch := make(chan amqp.Delivery)
		close(ch)
		return ch
	}
	br := &mockBroker{consumeFn: func(queue string) (<-chan amqp.Delivery, error) {
		return newClosedChan(), nil
	}}
	c := &Consumer{avatar: &mockAvatarRepo{}, s3: &mockStorage{}, broker: br, log: testLogger()}

	c.Run(context.Background())
	time.Sleep(50 * time.Millisecond)
}
