package avatars

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gophprofile/internal/domain"
)

func newGetRequest(id, size string) *http.Request {
	target := "/api/v1/avatars/" + id
	if size != "" {
		target += "?size=" + size
	}
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.SetPathValue("id", id)
	return req
}

func TestGet_Binary(t *testing.T) {
	payload := []byte{0xFF, 0xD8, 0xFF, 0x00}
	var gotSize string
	h := NewHandler(&mockService{
		imageFn: func(ctx context.Context, id, size string) ([]byte, string, error) {
			gotSize = size
			return payload, "image/png", nil
		},
	}, testLog)
	rec := httptest.NewRecorder()

	h.Get(rec, newGetRequest("avatar-1", ""))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("content-type = %q, want image/png", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "max-age=86400" {
		t.Fatalf("cache-control = %q", cc)
	}
	if rec.Header().Get("ETag") == "" {
		t.Fatal("expected ETag header")
	}
	if gotSize != "" {
		t.Fatalf("size passed = %q, want empty", gotSize)
	}
	if rec.Body.Len() != len(payload) {
		t.Fatalf("body len = %d, want %d", rec.Body.Len(), len(payload))
	}
}

func TestGet_ThumbnailSize(t *testing.T) {
	var gotSize string
	h := NewHandler(&mockService{
		imageFn: func(ctx context.Context, id, size string) ([]byte, string, error) {
			gotSize = size
			return []byte("thumb"), "image/jpeg", nil
		},
	}, testLog)
	rec := httptest.NewRecorder()

	h.Get(rec, newGetRequest("avatar-1", domain.Size300))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if gotSize != domain.Size300 {
		t.Fatalf("size = %q, want %q", gotSize, domain.Size300)
	}
}

func TestGet_NotModified(t *testing.T) {
	payload := []byte("same-bytes")
	h := NewHandler(&mockService{
		imageFn: func(ctx context.Context, id, size string) ([]byte, string, error) {
			return payload, "image/jpeg", nil
		},
	}, testLog)

	first := httptest.NewRecorder()
	h.Get(first, newGetRequest("avatar-1", ""))
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("expected ETag on first response")
	}

	req := newGetRequest("avatar-1", "")
	req.Header.Set("If-None-Match", etag)
	rec := httptest.NewRecorder()
	h.Get(rec, req)

	if rec.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotModified)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("expected empty body on 304, got %d bytes", rec.Body.Len())
	}
}

func TestGet_NotFound(t *testing.T) {
	h := NewHandler(&mockService{
		imageFn: func(ctx context.Context, id, size string) ([]byte, string, error) {
			return nil, "", domain.ErrNotFound
		},
	}, testLog)
	rec := httptest.NewRecorder()

	h.Get(rec, newGetRequest("missing", ""))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
