package v1

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

var testLog = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestNewHandler(t *testing.T) {
	h := NewHandler(nil, testLog)
	if h == nil {
		t.Fatal("expected non-nil handler")
	}
	if h.avatars == nil || h.users == nil {
		t.Fatal("expected sub-handlers to be set")
	}
}

func TestRoutes(t *testing.T) {
	h := NewHandler(nil, testLog)
	srv := h.Routes()

	req := httptest.NewRequest(http.MethodPost, "/avatars", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestRoutesUnknown(t *testing.T) {
	h := NewHandler(nil, testLog)
	srv := h.Routes()

	req := httptest.NewRequest(http.MethodGet, "/nope", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
