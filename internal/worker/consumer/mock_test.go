package consumer

import (
	"bytes"
	"context"
	"gophprofile/internal/domain"
	"image"
	"image/png"
	"io"
	"log/slog"
	"sync"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

type mockAvatarRepo struct {
	setProcessedFn func(ctx context.Context, id string, width, height int, thumbnails domain.ThumbnailKeys) error
	setStatusFn    func(ctx context.Context, id, status string) error

	mu       sync.Mutex
	statuses []string

	processedID     string
	processedWidth  int
	processedHeight int
	processedKeys   domain.ThumbnailKeys
	processedCalled bool
}

func (m *mockAvatarRepo) SetProcessed(ctx context.Context, id string, width, height int, thumbnails domain.ThumbnailKeys) error {
	m.mu.Lock()
	m.processedCalled = true
	m.processedID = id
	m.processedWidth = width
	m.processedHeight = height
	m.processedKeys = thumbnails
	m.mu.Unlock()
	if m.setProcessedFn != nil {
		return m.setProcessedFn(ctx, id, width, height, thumbnails)
	}
	return nil
}

func (m *mockAvatarRepo) SetStatus(ctx context.Context, id, status string) error {
	m.mu.Lock()
	m.statuses = append(m.statuses, status)
	m.mu.Unlock()
	if m.setStatusFn != nil {
		return m.setStatusFn(ctx, id, status)
	}
	return nil
}

func (m *mockAvatarRepo) hasStatus(status string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.statuses {
		if s == status {
			return true
		}
	}
	return false
}

type mockStorage struct {
	downloadFn func(ctx context.Context, bucket, key string) ([]byte, error)
	uploadFn   func(ctx context.Context, bucket, key string, r io.ReadSeeker) error
	deleteFn   func(ctx context.Context, bucket, key string) error

	mu           sync.Mutex
	uploadedKeys []string
	deletedKeys  []string
}

func (m *mockStorage) Download(ctx context.Context, bucket, key string) ([]byte, error) {
	return m.downloadFn(ctx, bucket, key)
}

func (m *mockStorage) Upload(ctx context.Context, bucket, key string, r io.ReadSeeker) error {
	m.mu.Lock()
	m.uploadedKeys = append(m.uploadedKeys, key)
	m.mu.Unlock()
	if m.uploadFn != nil {
		return m.uploadFn(ctx, bucket, key, r)
	}
	return nil
}

func (m *mockStorage) Delete(ctx context.Context, bucket, key string) error {
	m.mu.Lock()
	m.deletedKeys = append(m.deletedKeys, key)
	m.mu.Unlock()
	if m.deleteFn != nil {
		return m.deleteFn(ctx, bucket, key)
	}
	return nil
}

type mockBroker struct {
	consumeFn func(queue string) (<-chan amqp.Delivery, error)
}

func (m *mockBroker) Consume(queue string) (<-chan amqp.Delivery, error) {
	return m.consumeFn(queue)
}

type fakeAck struct {
	mu              sync.Mutex
	ackCalls        int
	nackCalls       int
	rejectCalls     int
	lastNackMulti   bool
	lastNackRequeue bool
	ackErr          error
	nackErr         error
}

func (f *fakeAck) Ack(tag uint64, multiple bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ackCalls++
	return f.ackErr
}

func (f *fakeAck) Nack(tag uint64, multiple, requeue bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nackCalls++
	f.lastNackMulti = multiple
	f.lastNackRequeue = requeue
	return f.nackErr
}

func (f *fakeAck) Reject(tag uint64, requeue bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rejectCalls++
	return nil
}

func (f *fakeAck) acks() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ackCalls
}

func (f *fakeAck) nacks() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.nackCalls
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func validPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}
