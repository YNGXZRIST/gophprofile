package route

import (
	v1 "gophprofile/internal/server/handler/api/v1"
	"gophprofile/internal/server/handler/ops"
	"gophprofile/internal/server/handler/web"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNewWithAllOptions(t *testing.T) {
	handler, err := New(
		WithAPIV1(v1.NewHandler(nil, testLogger())),
		WithWeb(web.NewHandler(nil, testLogger())),
		WithOps(ops.NewHandler(nil, testLogger())),
	)
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}
	if handler == nil {
		t.Fatal("New() handler = nil, want non-nil")
	}

	req := httptest.NewRequest(http.MethodGet, "/unknown-route", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown route status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestNewNoOptions(t *testing.T) {
	handler, err := New()
	if err != nil {
		t.Fatalf("New() error = %v, want nil", err)
	}
	if handler == nil {
		t.Fatal("New() handler = nil, want non-nil")
	}
}

func TestNewOptionError(t *testing.T) {
	handler, err := New(WithAPIV1(nil))
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
	if handler != nil {
		t.Errorf("New() handler = %v, want nil", handler)
	}
}

func TestWithAPIV1(t *testing.T) {
	o := &Opt{}
	if err := WithAPIV1(nil)(o); err == nil {
		t.Error("WithAPIV1(nil) error = nil, want error")
	}

	h := v1.NewHandler(nil, testLogger())
	if err := WithAPIV1(h)(o); err != nil {
		t.Fatalf("WithAPIV1(h) error = %v, want nil", err)
	}
	if o.api != h {
		t.Error("WithAPIV1 did not set api handler")
	}
}

func TestWithWeb(t *testing.T) {
	o := &Opt{}
	if err := WithWeb(nil)(o); err == nil {
		t.Error("WithWeb(nil) error = nil, want error")
	}

	h := web.NewHandler(nil, testLogger())
	if err := WithWeb(h)(o); err != nil {
		t.Fatalf("WithWeb(h) error = %v, want nil", err)
	}
	if o.web != h {
		t.Error("WithWeb did not set web handler")
	}
}

func TestWithOps(t *testing.T) {
	o := &Opt{}
	if err := WithOps(nil)(o); err == nil {
		t.Error("WithOps(nil) error = nil, want error")
	}

	h := ops.NewHandler(nil, testLogger())
	if err := WithOps(h)(o); err != nil {
		t.Fatalf("WithOps(h) error = %v, want nil", err)
	}
	if o.ops != h {
		t.Error("WithOps did not set ops handler")
	}
}
