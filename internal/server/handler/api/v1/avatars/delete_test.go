package avatars

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"gophprofile/internal/domain"
	"gophprofile/internal/server/middleware"
)

func newDeleteRequest(id, userID string) *http.Request {
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/avatars/"+id, nil)
	req.SetPathValue("id", id)
	if userID != "" {
		ctx := context.WithValue(req.Context(), middleware.CtxXUserID, userID)
		req = req.WithContext(ctx)
	}
	return req
}

func TestDelete_MissingUserID(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	rec := httptest.NewRecorder()

	h.Delete(rec, newDeleteRequest("avatar-1", ""))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestDelete_NotFound(t *testing.T) {
	h := NewHandler(&mockService{
		getFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return nil, domain.ErrNotFound
		},
	}, testLog)
	rec := httptest.NewRecorder()

	h.Delete(rec, newDeleteRequest("missing", "user-1"))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestDelete_GetInternalError(t *testing.T) {
	h := NewHandler(&mockService{
		getFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return nil, errors.New("db down")
		},
	}, testLog)
	rec := httptest.NewRecorder()

	h.Delete(rec, newDeleteRequest("avatar-1", "user-1"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestDelete_Forbidden(t *testing.T) {
	h := NewHandler(&mockService{
		getFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return &domain.Avatar{ID: id, UserID: "owner"}, nil
		},
	}, testLog)
	rec := httptest.NewRecorder()

	h.Delete(rec, newDeleteRequest("avatar-1", "attacker"))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestDelete_DeleteInternalError(t *testing.T) {
	h := NewHandler(&mockService{
		getFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return &domain.Avatar{ID: id, UserID: "user-1"}, nil
		},
		deleteFn: func(ctx context.Context, id string) error {
			return errors.New("delete failed")
		},
	}, testLog)
	rec := httptest.NewRecorder()

	h.Delete(rec, newDeleteRequest("avatar-1", "user-1"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestDelete_Success(t *testing.T) {
	var deletedID string
	h := NewHandler(&mockService{
		getFn: func(ctx context.Context, id string) (*domain.Avatar, error) {
			return &domain.Avatar{ID: id, UserID: "user-1"}, nil
		},
		deleteFn: func(ctx context.Context, id string) error {
			deletedID = id
			return nil
		},
	}, testLog)
	rec := httptest.NewRecorder()

	h.Delete(rec, newDeleteRequest("avatar-1", "user-1"))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if deletedID != "avatar-1" {
		t.Fatalf("deleted id = %q, want %q", deletedID, "avatar-1")
	}
}

func TestGet_InternalError(t *testing.T) {
	h := NewHandler(&mockService{
		imageFn: func(ctx context.Context, id, size string) ([]byte, string, error) {
			return nil, "", errors.New("storage down")
		},
	}, testLog)
	rec := httptest.NewRecorder()

	h.Get(rec, newGetRequest("avatar-1", ""))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
