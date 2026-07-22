package avatars

import (
	"bytes"
	"context"
	"encoding/json"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newMultipartRequest(t *testing.T, fieldName, fileName, contentType, content, userID string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreatePart(map[string][]string{
		"Content-Disposition": {`form-data; name="` + fieldName + `"; filename="` + fileName + `"`},
		"Content-Type":        {contentType},
	})
	if err != nil {
		t.Fatalf("create part: %v", err)
	}
	if _, err = io.Copy(part, strings.NewReader(content)); err != nil {
		t.Fatalf("copy content: %v", err)
	}
	if err = writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/avatars", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if len(userID) > 0 {
		req.Header.Set("X-User-ID", userID)
	}
	return req
}

func TestAdd_MissingUserID(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/avatars", nil)
	rec := httptest.NewRecorder()

	h.Add(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestAdd_InvalidMultipart(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/avatars", strings.NewReader("not multipart"))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=xxx")
	req.Header.Set("X-User-ID", "user-1")
	rec := httptest.NewRecorder()

	h.Add(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var body errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != httpx.InvalidRequest {
		t.Fatalf("error = %q, want %q", body.Error, httpx.InvalidRequest)
	}
}

func TestAdd_MissingFile(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if err := writer.WriteField("other", "value"); err != nil {
		t.Fatalf("write field: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/avatars", &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-User-ID", "user-1")
	rec := httptest.NewRecorder()

	h.Add(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var body errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Details != "file is required" {
		t.Fatalf("details = %q, want %q", body.Details, "file is required")
	}
}

func TestAdd_FileTooLarge(t *testing.T) {
	h := NewHandler(&mockService{
		uploadFn: func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
			return nil, domain.ErrFileTooLarge
		},
	}, testLog)
	req := newMultipartRequest(t, "file", "a.png", "image/png", "data", "user-1")
	rec := httptest.NewRecorder()

	h.Add(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
	var body errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != "File too large" {
		t.Fatalf("error = %q, want %q", body.Error, "File too large")
	}
	if body.MaxSize != domain.MaxAvatarSize {
		t.Fatalf("max_size = %d, want %d", body.MaxSize, int64(domain.MaxAvatarSize))
	}
}

func TestAdd_InvalidContentType(t *testing.T) {
	h := NewHandler(&mockService{
		uploadFn: func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
			return nil, domain.ErrInvalidContentType
		},
	}, testLog)
	req := newMultipartRequest(t, "file", "a.txt", "text/plain", "data", "user-1")
	rec := httptest.NewRecorder()

	h.Add(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	var body errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != "Invalid file format" {
		t.Fatalf("error = %q, want %q", body.Error, "Invalid file format")
	}
}

func TestAdd_InternalError(t *testing.T) {
	h := NewHandler(&mockService{
		uploadFn: func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
			return nil, io.ErrUnexpectedEOF
		},
	}, testLog)
	req := newMultipartRequest(t, "file", "a.png", "image/png", "data", "user-1")
	rec := httptest.NewRecorder()

	h.Add(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestAdd_Success(t *testing.T) {
	created := time.Date(2026, 7, 6, 10, 0, 0, 0, time.UTC)
	var gotUserID, gotFileName, gotMime string
	var gotSize int64
	h := NewHandler(&mockService{
		uploadFn: func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
			gotUserID, gotFileName, gotMime, gotSize = userID, fileName, mimeType, size
			return &domain.Avatar{
				ID:               "avatar-1",
				UserID:           userID,
				ProcessingStatus: domain.StatusSuccess,
				CreatedAt:        created,
			}, nil
		},
	}, testLog)
	req := newMultipartRequest(t, "image", "photo.png", "image/png", "payload", "user-42")
	rec := httptest.NewRecorder()

	h.Add(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	var body addResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ID != "avatar-1" {
		t.Fatalf("id = %q, want %q", body.ID, "avatar-1")
	}
	if body.UserID != "user-42" {
		t.Fatalf("user_id = %q, want %q", body.UserID, "user-42")
	}
	if body.URL != "/api/v1/avatars/avatar-1" {
		t.Fatalf("url = %q, want %q", body.URL, "/api/v1/avatars/avatar-1")
	}
	if body.Status != "ready" {
		t.Fatalf("status = %q, want %q", body.Status, "ready")
	}
	if !body.CreatedAt.Equal(created) {
		t.Fatalf("created_at = %v, want %v", body.CreatedAt, created)
	}
	if gotUserID != "user-42" || gotFileName != "photo.png" || gotMime != "image/png" || gotSize == 0 {
		t.Fatalf("upload args = %q %q %q %d", gotUserID, gotFileName, gotMime, gotSize)
	}
}

func TestApiStatus(t *testing.T) {
	cases := map[string]string{
		domain.StatusReady:     "ready",
		domain.StatusSuccess:   "ready",
		domain.StatusFailed:    "failed",
		domain.StatusPending:   "processing",
		domain.StatusRunning:   "processing",
		domain.StatusUploading: "processing",
	}
	for in, want := range cases {
		if got := apiStatus(in); got != want {
			t.Fatalf("apiStatus(%q) = %q, want %q", in, got, want)
		}
	}
}
