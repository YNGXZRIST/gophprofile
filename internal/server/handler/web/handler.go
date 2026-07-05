package web

import (
	"context"
	"io"
	"net/http"

	"gophprofile/internal/domain"
)

// Service is the narrow set of avatar operations the web handler needs.
type Service interface {
	Upload(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error)
	ListUserAvatars(ctx context.Context, userID string) ([]domain.Avatar, error)
}

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /upload", h.UploadForm)
	mux.HandleFunc("POST /upload", h.UploadSubmit)
	mux.HandleFunc("GET /gallery/{userID}", h.Gallery)

	return mux
}
