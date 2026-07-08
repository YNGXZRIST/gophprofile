package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
)

type mockPinger struct {
	PingFunc func() error
	err      error
}

func (m *mockPinger) Ping() error {
	if m.PingFunc != nil {
		return m.PingFunc()
	}
	return m.err
}

type mockCtxPinger struct {
	PingFunc func(ctx context.Context) error
	err      error
}

func (m *mockCtxPinger) Ping(ctx context.Context) error {
	if m.PingFunc != nil {
		return m.PingFunc(ctx)
	}
	return m.err
}

func newTestHealthService(db, broker *mockPinger, s3 *mockCtxPinger) *HealthService {
	return NewHealthService(HealthProp{
		DB:     db,
		S3:     s3,
		Broker: broker,
		Log:    slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
}

func TestHealthCheckAllOK(t *testing.T) {
	svc := newTestHealthService(&mockPinger{}, &mockPinger{}, &mockCtxPinger{})

	resp := svc.HealthCheck(t.Context())

	if resp.StatusDB != statusOK {
		t.Errorf("StatusDB = %q, want %q", resp.StatusDB, statusOK)
	}
	if resp.StatusS3 != statusOK {
		t.Errorf("StatusS3 = %q, want %q", resp.StatusS3, statusOK)
	}
	if resp.StatusBroker != statusOK {
		t.Errorf("StatusBroker = %q, want %q", resp.StatusBroker, statusOK)
	}
	if !resp.Healthy() {
		t.Error("Healthy() = false, want true")
	}
}

func TestHealthCheckDBError(t *testing.T) {
	svc := newTestHealthService(&mockPinger{err: errors.New("db down")}, &mockPinger{}, &mockCtxPinger{})

	resp := svc.HealthCheck(t.Context())

	if resp.StatusDB != statusError {
		t.Errorf("StatusDB = %q, want %q", resp.StatusDB, statusError)
	}
	if resp.StatusS3 != statusOK {
		t.Errorf("StatusS3 = %q, want %q", resp.StatusS3, statusOK)
	}
	if resp.StatusBroker != statusOK {
		t.Errorf("StatusBroker = %q, want %q", resp.StatusBroker, statusOK)
	}
	if resp.Healthy() {
		t.Error("Healthy() = true, want false")
	}
}

func TestHealthCheckS3Error(t *testing.T) {
	svc := newTestHealthService(&mockPinger{}, &mockPinger{}, &mockCtxPinger{err: errors.New("s3 down")})

	resp := svc.HealthCheck(t.Context())

	if resp.StatusS3 != statusError {
		t.Errorf("StatusS3 = %q, want %q", resp.StatusS3, statusError)
	}
	if resp.StatusDB != statusOK {
		t.Errorf("StatusDB = %q, want %q", resp.StatusDB, statusOK)
	}
	if resp.StatusBroker != statusOK {
		t.Errorf("StatusBroker = %q, want %q", resp.StatusBroker, statusOK)
	}
	if resp.Healthy() {
		t.Error("Healthy() = true, want false")
	}
}

func TestHealthCheckBrokerError(t *testing.T) {
	svc := newTestHealthService(&mockPinger{}, &mockPinger{err: errors.New("broker down")}, &mockCtxPinger{})

	resp := svc.HealthCheck(t.Context())

	if resp.StatusBroker != statusError {
		t.Errorf("StatusBroker = %q, want %q", resp.StatusBroker, statusError)
	}
	if resp.StatusDB != statusOK {
		t.Errorf("StatusDB = %q, want %q", resp.StatusDB, statusOK)
	}
	if resp.StatusS3 != statusOK {
		t.Errorf("StatusS3 = %q, want %q", resp.StatusS3, statusOK)
	}
	if resp.Healthy() {
		t.Error("Healthy() = true, want false")
	}
}

func TestHealthCheckS3ReceivesContext(t *testing.T) {
	type ctxKey string
	key := ctxKey("marker")
	var got any

	s3 := &mockCtxPinger{PingFunc: func(ctx context.Context) error {
		got = ctx.Value(key)
		return nil
	}}
	svc := newTestHealthService(&mockPinger{}, &mockPinger{}, s3)

	ctx := context.WithValue(t.Context(), key, "present")
	svc.HealthCheck(ctx)

	if got != "present" {
		t.Errorf("s3 ping context value = %v, want %q", got, "present")
	}
}

func TestResponseHealthHealthy(t *testing.T) {
	tests := []struct {
		name   string
		db     string
		s3     string
		broker string
		want   bool
	}{
		{"all ok", statusOK, statusOK, statusOK, true},
		{"db error", statusError, statusOK, statusOK, false},
		{"s3 error", statusOK, statusError, statusOK, false},
		{"broker error", statusOK, statusOK, statusError, false},
		{"all error", statusError, statusError, statusError, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := ResponseHealth{
				StatusDB:     tt.db,
				StatusS3:     tt.s3,
				StatusBroker: tt.broker,
			}
			if got := r.Healthy(); got != tt.want {
				t.Errorf("Healthy() = %v, want %v", got, tt.want)
			}
		})
	}
}
