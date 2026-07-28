package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithXUserID(t *testing.T) {
	var got string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = r.Context().Value(CtxXUserID).(string)
		w.WriteHeader(http.StatusOK)
	})

	h := WithXUserID(next)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-User-ID", "user-42")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got != "user-42" {
		t.Fatalf("ctx user id = %q, want %q", got, "user-42")
	}
}

func TestWithXUserID_Empty(t *testing.T) {
	var got string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = r.Context().Value(CtxXUserID).(string)
	})

	h := WithXUserID(next)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if got != "" {
		t.Fatalf("ctx user id = %q, want empty", got)
	}
}
