package web

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gophprofile/internal/domain"
)

var testLog = slog.New(slog.NewTextHandler(io.Discard, nil))

type mockService struct {
	uploadFunc func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error)
	listFunc   func(ctx context.Context, userID string) ([]domain.Avatar, error)
}

func (m *mockService) Upload(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
	return m.uploadFunc(ctx, userID, fileName, mimeType, size, body)
}

func (m *mockService) ListUserAvatars(ctx context.Context, userID string) ([]domain.Avatar, error) {
	return m.listFunc(ctx, userID)
}

func multipartUpload(t *testing.T, fields map[string]string, fileField, fileName string, fileData []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("write field: %v", err)
		}
	}
	if fileField != "" {
		fw, err := mw.CreateFormFile(fileField, fileName)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err = fw.Write(fileData); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	return body, mw.FormDataContentType()
}

func TestNewHandler(t *testing.T) {
	svc := &mockService{}
	h := NewHandler(svc, testLog)
	if h == nil {
		t.Fatal("expected non-nil handler")
	}
	if h.svc != svc {
		t.Fatal("expected handler to store provided service")
	}
}

func TestUploadForm(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/upload", nil)

	h.UploadForm(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("expected text/html content type, got %q", ct)
	}
	if rec.Body.Len() == 0 {
		t.Fatal("expected non-empty embedded page body")
	}
}

func TestRoutesUploadForm(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	srv := httptest.NewServer(h.Routes())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/upload")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if len(body) == 0 {
		t.Fatal("expected non-empty body from routed UploadForm")
	}
}

func TestUploadSubmitInvalidForm(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(""))
	req.Header.Set("Content-Type", "text/plain")

	h.UploadSubmit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-multipart body, got %d", rec.Code)
	}
}

func TestUploadSubmitMissingUserID(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	body, ct := multipartUpload(t, nil, "image", "a.jpg", []byte("data"))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", ct)

	h.UploadSubmit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing userId, got %d", rec.Code)
	}
}

func TestUploadSubmitSuccess(t *testing.T) {
	called := false
	h := NewHandler(&mockService{
		uploadFunc: func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
			called = true
			if userID != "user-1" {
				t.Fatalf("expected userID user-1, got %q", userID)
			}
			return &domain.Avatar{ID: "a1", UserID: userID}, nil
		},
	}, testLog)
	body, ct := multipartUpload(t, map[string]string{"userId": "user-1"}, "image", "a.jpg", []byte("data"))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", ct)

	h.UploadSubmit(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	if !called {
		t.Fatal("expected Upload to be called")
	}
}

func TestGallerySuccess(t *testing.T) {
	h := NewHandler(&mockService{
		listFunc: func(ctx context.Context, userID string) ([]domain.Avatar, error) {
			return []domain.Avatar{{ID: "a1", ProcessingStatus: domain.StatusSuccess}}, nil
		},
	}, testLog)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/gallery/user-1", nil)
	req.SetPathValue("userID", "user-1")

	h.Gallery(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("expected text/html, got %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "a1") {
		t.Fatalf("expected avatar id in body, got %q", rec.Body.String())
	}
}

func TestGalleryEmpty(t *testing.T) {
	h := NewHandler(&mockService{
		listFunc: func(ctx context.Context, userID string) ([]domain.Avatar, error) {
			return nil, nil
		},
	}, testLog)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/gallery/user-1", nil)
	req.SetPathValue("userID", "user-1")

	h.Gallery(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "No avatars yet") {
		t.Fatalf("expected empty-state text, got %q", rec.Body.String())
	}
}

func TestGalleryError(t *testing.T) {
	h := NewHandler(&mockService{
		listFunc: func(ctx context.Context, userID string) ([]domain.Avatar, error) {
			return nil, errors.New("db down")
		},
	}, testLog)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/gallery/user-1", nil)
	req.SetPathValue("userID", "user-1")

	h.Gallery(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestUploadSubmitMissingFile(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	body, ct := multipartUpload(t, map[string]string{"userId": "user-1"}, "", "", nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", ct)

	h.UploadSubmit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing file, got %d", rec.Code)
	}
}

func TestUploadSubmitFileTooLarge(t *testing.T) {
	h := NewHandler(&mockService{
		uploadFunc: func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
			return nil, domain.ErrFileTooLarge
		},
	}, testLog)
	body, ct := multipartUpload(t, map[string]string{"userId": "user-1"}, "image", "a.jpg", []byte("data"))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", ct)

	h.UploadSubmit(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", rec.Code)
	}
}

func TestUploadSubmitInvalidContentType(t *testing.T) {
	h := NewHandler(&mockService{
		uploadFunc: func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
			return nil, domain.ErrInvalidContentType
		},
	}, testLog)
	body, ct := multipartUpload(t, map[string]string{"userId": "user-1"}, "image", "a.txt", []byte("data"))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", ct)

	h.UploadSubmit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUploadSubmitInternalError(t *testing.T) {
	h := NewHandler(&mockService{
		uploadFunc: func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
			return nil, errors.New("boom")
		},
	}, testLog)
	body, ct := multipartUpload(t, map[string]string{"userId": "user-1"}, "image", "a.jpg", []byte("data"))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", ct)

	h.UploadSubmit(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
