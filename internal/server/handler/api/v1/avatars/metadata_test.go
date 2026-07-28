package avatars

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gophprofile/internal/domain"
)

func newMetadataRequest(id, userID string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/avatars/"+id+"/metadata", nil)
	req.SetPathValue("id", id)
	if len(userID) > 0 {
		req.Header.Set("X-User-ID", userID)
	}
	return req
}

func TestMetadata_PublicNoHeader(t *testing.T) {
	h := NewHandler(&mockService{
		metadataFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return &domain.Avatar{ID: id, UserID: "owner"}, nil
		},
	}, testLog)
	req := newMetadataRequest("avatar-1", "")
	rec := httptest.NewRecorder()

	h.Metadata(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestMetadata_NotFound(t *testing.T) {
	h := NewHandler(&mockService{
		metadataFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return nil, domain.ErrNotFound
		},
	}, testLog)
	req := newMetadataRequest("missing", "user-1")
	rec := httptest.NewRecorder()

	h.Metadata(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	var body errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error != "Avatar not found" {
		t.Fatalf("error = %q, want %q", body.Error, "Avatar not found")
	}
}

func TestMetadata_InternalError(t *testing.T) {
	h := NewHandler(&mockService{
		metadataFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return nil, errors.New("db down")
		},
	}, testLog)
	req := newMetadataRequest("avatar-1", "user-1")
	rec := httptest.NewRecorder()

	h.Metadata(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestMetadata_PublicOtherUser(t *testing.T) {
	h := NewHandler(&mockService{
		metadataFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return &domain.Avatar{ID: id, UserID: "owner"}, nil
		},
	}, testLog)
	req := newMetadataRequest("avatar-1", "attacker")
	rec := httptest.NewRecorder()

	h.Metadata(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body metadataResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.UserID != "owner" {
		t.Fatalf("user = %q, want %q", body.UserID, "owner")
	}
}

func TestMetadata_Success(t *testing.T) {
	width, height := 640, 480
	created := time.Date(2026, 7, 6, 10, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	h := NewHandler(&mockService{
		metadataFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return &domain.Avatar{
				ID:            id,
				UserID:        "user-1",
				FileName:      "photo.png",
				MimeType:      "image/png",
				SizeBytes:     2048,
				Width:         &width,
				Height:        &height,
				ThumbnailKeys: domain.ThumbnailKeys{"small": "thumbs/small.png"},
				CreatedAt:     created,
				UpdatedAt:     updated,
			}, nil
		},
	}, testLog)
	req := newMetadataRequest("avatar-1", "user-1")
	rec := httptest.NewRecorder()

	h.Metadata(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body metadataResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ID != "avatar-1" || body.UserID != "user-1" {
		t.Fatalf("id/user = %q/%q", body.ID, body.UserID)
	}
	if body.FileName != "photo.png" || body.MimeType != "image/png" {
		t.Fatalf("file/mime = %q/%q", body.FileName, body.MimeType)
	}
	if body.Size != 2048 {
		t.Fatalf("size = %d, want 2048", body.Size)
	}
	if body.Dimensions.Width != width || body.Dimensions.Height != height {
		t.Fatalf("dimensions = %+v", body.Dimensions)
	}
	if len(body.Thumbnails) != 1 {
		t.Fatalf("thumbnails len = %d, want 1", len(body.Thumbnails))
	}
	if body.Thumbnails[0].Size != "small" || body.Thumbnails[0].URL != "thumbs/small.png" {
		t.Fatalf("thumbnail = %+v", body.Thumbnails[0])
	}
	if !body.CreatedAt.Equal(created) || !body.UpdatedAt.Equal(updated) {
		t.Fatalf("timestamps = %v / %v", body.CreatedAt, body.UpdatedAt)
	}
}

func TestMetadata_NilDimensions(t *testing.T) {
	h := NewHandler(&mockService{
		metadataFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return &domain.Avatar{ID: id, UserID: "user-1"}, nil
		},
	}, testLog)
	req := newMetadataRequest("avatar-1", "user-1")
	rec := httptest.NewRecorder()

	h.Metadata(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body metadataResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Dimensions.Width != 0 || body.Dimensions.Height != 0 {
		t.Fatalf("dimensions = %+v, want zero", body.Dimensions)
	}
	if len(body.Thumbnails) != 0 {
		t.Fatalf("thumbnails len = %d, want 0", len(body.Thumbnails))
	}
}
