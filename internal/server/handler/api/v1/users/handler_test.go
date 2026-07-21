package users

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"gophprofile/internal/domain"
	"gophprofile/internal/server/middleware"
)

var testLog = slog.New(slog.NewTextHandler(io.Discard, nil))

type mockService struct {
	getFunc    func(ctx context.Context, userID string) (*domain.Avatar, error)
	listFunc   func(ctx context.Context, userID string) ([]domain.Avatar, error)
	deleteFunc func(ctx context.Context, userID string) error
}

func (m *mockService) GetUserAvatar(ctx context.Context, userID string) (*domain.Avatar, error) {
	return m.getFunc(ctx, userID)
}

func (m *mockService) ListUserAvatars(ctx context.Context, userID string) ([]domain.Avatar, error) {
	return m.listFunc(ctx, userID)
}

func (m *mockService) DeleteUserAvatar(ctx context.Context, userID string) error {
	return m.deleteFunc(ctx, userID)
}

func requestWithUser(method, target, callerID string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	if callerID != "" {
		ctx := context.WithValue(req.Context(), middleware.CtxXUserID, callerID)
		req = req.WithContext(ctx)
	}
	return req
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

func TestAvatarFound(t *testing.T) {
	h := NewHandler(&mockService{
		getFunc: func(ctx context.Context, userID string) (*domain.Avatar, error) {
			return &domain.Avatar{ID: "a1", UserID: userID, ProcessingStatus: domain.StatusSuccess}, nil
		},
	}, testLog)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users/u1/avatar", nil)
	req.SetPathValue("userID", "u1")

	h.Avatar(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAvatarNotFound(t *testing.T) {
	h := NewHandler(&mockService{
		getFunc: func(ctx context.Context, userID string) (*domain.Avatar, error) {
			return nil, domain.ErrNotFound
		},
	}, testLog)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users/u1/avatar", nil)
	req.SetPathValue("userID", "u1")

	h.Avatar(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestAvatars(t *testing.T) {
	h := NewHandler(&mockService{
		listFunc: func(ctx context.Context, userID string) ([]domain.Avatar, error) {
			return []domain.Avatar{{ID: "a1"}, {ID: "a2"}}, nil
		},
	}, testLog)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users/u1/avatars", nil)
	req.SetPathValue("userID", "u1")

	h.Avatars(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestAvatarsError(t *testing.T) {
	h := NewHandler(&mockService{
		listFunc: func(ctx context.Context, userID string) ([]domain.Avatar, error) {
			return nil, errors.New("boom")
		},
	}, testLog)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users/u1/avatars", nil)
	req.SetPathValue("userID", "u1")

	h.Avatars(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestDeleteAvatarMissingUserID(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	rec := httptest.NewRecorder()
	req := requestWithUser(http.MethodDelete, "/users/u1/avatar", "")
	req.SetPathValue("userID", "u1")

	h.DeleteAvatar(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestDeleteAvatarForbidden(t *testing.T) {
	h := NewHandler(&mockService{}, testLog)
	rec := httptest.NewRecorder()
	req := requestWithUser(http.MethodDelete, "/users/u1/avatar", "other")
	req.SetPathValue("userID", "u1")

	h.DeleteAvatar(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestDeleteAvatarNotFound(t *testing.T) {
	h := NewHandler(&mockService{
		deleteFunc: func(ctx context.Context, userID string) error {
			return domain.ErrNotFound
		},
	}, testLog)
	rec := httptest.NewRecorder()
	req := requestWithUser(http.MethodDelete, "/users/u1/avatar", "u1")
	req.SetPathValue("userID", "u1")

	h.DeleteAvatar(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestDeleteAvatarSuccess(t *testing.T) {
	called := false
	h := NewHandler(&mockService{
		deleteFunc: func(ctx context.Context, userID string) error {
			called = true
			return nil
		},
	}, testLog)
	rec := httptest.NewRecorder()
	req := requestWithUser(http.MethodDelete, "/users/u1/avatar", "u1")
	req.SetPathValue("userID", "u1")

	h.DeleteAvatar(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
	if !called {
		t.Fatal("expected DeleteUserAvatar to be called")
	}
}
