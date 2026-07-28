package ops

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"gophprofile/internal/server/service"
)

var testLog = slog.New(slog.NewTextHandler(io.Discard, nil))

type stubPinger struct{ err error }

func (p stubPinger) Ping() error { return p.err }

type stubCtxPinger struct{ err error }

func (p stubCtxPinger) Ping(context.Context) error { return p.err }

func newHealthHandler(db, broker, s3 error) *Handler {
	svc := service.NewHealthService(service.HealthProp{
		DB:     stubPinger{err: db},
		S3:     stubCtxPinger{err: s3},
		Broker: stubPinger{err: broker},
		Log:    testLog,
	})
	return NewHandler(svc, testLog)
}

func TestHealth_Healthy(t *testing.T) {
	h := newHealthHandler(nil, nil, nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	h.Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestHealth_Unhealthy(t *testing.T) {
	h := newHealthHandler(errors.New("db down"), nil, nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	h.Health(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

type failWriter struct{ header http.Header }

func (f *failWriter) Header() http.Header {
	if f.header == nil {
		f.header = http.Header{}
	}
	return f.header
}

func (f *failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func (f *failWriter) WriteHeader(int) {}

func TestHealth_WriteError(t *testing.T) {
	h := newHealthHandler(nil, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	h.Health(&failWriter{}, req)
}
