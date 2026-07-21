package publisher

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"gophprofile/internal/repository"

	amqp "github.com/rabbitmq/amqp091-go"
)

type publishCall struct {
	queue string
	body  []byte
}

type mockOutbox struct {
	fetchFunc func(ctx context.Context, limit int) ([]repository.OutboxMessage, error)
	markFunc  func(ctx context.Context, id string) error

	mu          sync.Mutex
	fetchCalls  int
	markedIDs   []string
	fetchLimits []int
}

func (m *mockOutbox) FetchUnpublished(ctx context.Context, limit int) ([]repository.OutboxMessage, error) {
	m.mu.Lock()
	m.fetchCalls++
	m.fetchLimits = append(m.fetchLimits, limit)
	m.mu.Unlock()
	return m.fetchFunc(ctx, limit)
}

func (m *mockOutbox) MarkPublished(ctx context.Context, id string) error {
	m.mu.Lock()
	m.markedIDs = append(m.markedIDs, id)
	m.mu.Unlock()
	return m.markFunc(ctx, id)
}

type mockBroker struct {
	publishFunc func(ctx context.Context, queue string, body []byte) error

	mu    sync.Mutex
	calls []publishCall
}

func (m *mockBroker) PublishRaw(ctx context.Context, queue, id string, body []byte, headers amqp.Table) error {
	m.mu.Lock()
	m.calls = append(m.calls, publishCall{queue: queue, body: body})
	m.mu.Unlock()
	return m.publishFunc(ctx, queue, body)
}

func TestProcessBatchFetchError(t *testing.T) {
	outbox := &mockOutbox{
		fetchFunc: func(ctx context.Context, limit int) ([]repository.OutboxMessage, error) {
			return nil, errors.New("fetch failed")
		},
		markFunc: func(ctx context.Context, id string) error { return nil },
	}
	broker := &mockBroker{
		publishFunc: func(ctx context.Context, queue string, body []byte) error { return nil },
	}

	p := NewPublisher(Props{Interval: time.Hour, Outbox: outbox, Broker: broker})
	p.processBatch(context.Background())

	if len(broker.calls) != 0 {
		t.Fatalf("expected no publishes, got %d", len(broker.calls))
	}
	if len(outbox.markedIDs) != 0 {
		t.Fatalf("expected no marks, got %d", len(outbox.markedIDs))
	}
	if outbox.fetchLimits[0] != limit {
		t.Fatalf("expected fetch limit %d, got %d", limit, outbox.fetchLimits[0])
	}
}

func TestProcessBatchSuccess(t *testing.T) {
	msgs := []repository.OutboxMessage{
		{ID: "1", Queue: "q1", Payload: []byte("p1")},
		{ID: "2", Queue: "q2", Payload: []byte("p2")},
	}
	outbox := &mockOutbox{
		fetchFunc: func(ctx context.Context, limit int) ([]repository.OutboxMessage, error) {
			return msgs, nil
		},
		markFunc: func(ctx context.Context, id string) error { return nil },
	}
	broker := &mockBroker{
		publishFunc: func(ctx context.Context, queue string, body []byte) error { return nil },
	}

	p := NewPublisher(Props{Interval: time.Hour, Outbox: outbox, Broker: broker})
	p.processBatch(context.Background())

	wantCalls := []publishCall{
		{queue: "q1", body: []byte("p1")},
		{queue: "q2", body: []byte("p2")},
	}
	if !reflect.DeepEqual(broker.calls, wantCalls) {
		t.Fatalf("publish calls mismatch: got %+v want %+v", broker.calls, wantCalls)
	}

	wantIDs := []string{"1", "2"}
	if !reflect.DeepEqual(outbox.markedIDs, wantIDs) {
		t.Fatalf("marked IDs mismatch: got %v want %v", outbox.markedIDs, wantIDs)
	}
}

func TestProcessBatchContinuesOnPublishError(t *testing.T) {
	msgs := []repository.OutboxMessage{
		{ID: "1", Queue: "q1", Payload: []byte("p1")},
		{ID: "2", Queue: "q2", Payload: []byte("p2")},
	}
	outbox := &mockOutbox{
		fetchFunc: func(ctx context.Context, limit int) ([]repository.OutboxMessage, error) {
			return msgs, nil
		},
		markFunc: func(ctx context.Context, id string) error { return nil },
	}
	broker := &mockBroker{
		publishFunc: func(ctx context.Context, queue string, body []byte) error {
			return errors.New("publish failed")
		},
	}

	p := NewPublisher(Props{Interval: time.Hour, Outbox: outbox, Broker: broker})
	p.processBatch(context.Background())

	if len(broker.calls) != 2 {
		t.Fatalf("expected both events attempted despite publish errors, got %d", len(broker.calls))
	}
	if len(outbox.markedIDs) != 0 {
		t.Fatalf("expected no marks after publish error, got %v", outbox.markedIDs)
	}
}

func TestProcessBatchContinuesOnMarkError(t *testing.T) {
	msgs := []repository.OutboxMessage{
		{ID: "1", Queue: "q1", Payload: []byte("p1")},
		{ID: "2", Queue: "q2", Payload: []byte("p2")},
	}
	outbox := &mockOutbox{
		fetchFunc: func(ctx context.Context, limit int) ([]repository.OutboxMessage, error) {
			return msgs, nil
		},
		markFunc: func(ctx context.Context, id string) error {
			return errors.New("mark failed")
		},
	}
	broker := &mockBroker{
		publishFunc: func(ctx context.Context, queue string, body []byte) error { return nil },
	}

	p := NewPublisher(Props{Interval: time.Hour, Outbox: outbox, Broker: broker})
	p.processBatch(context.Background())

	if len(broker.calls) != 2 {
		t.Fatalf("expected both events published despite mark errors, got %d", len(broker.calls))
	}
	if !reflect.DeepEqual(outbox.markedIDs, []string{"1", "2"}) {
		t.Fatalf("expected mark attempts for both IDs, got %v", outbox.markedIDs)
	}
}

func TestRunStopsOnContextCancel(t *testing.T) {
	outbox := &mockOutbox{
		fetchFunc: func(ctx context.Context, limit int) ([]repository.OutboxMessage, error) {
			return nil, nil
		},
		markFunc: func(ctx context.Context, id string) error { return nil },
	}
	broker := &mockBroker{
		publishFunc: func(ctx context.Context, queue string, body []byte) error { return nil },
	}

	p := NewPublisher(Props{Interval: time.Millisecond, Outbox: outbox, Broker: broker})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		p.Run(ctx)
		close(done)
	}()

	time.Sleep(5 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return after context cancel")
	}
}
