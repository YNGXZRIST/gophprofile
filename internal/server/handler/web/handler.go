package web

import (
	"context"
	"gophprofile/internal/domain"
	"io"
	"log/slog"
	"net/http"
)

// Service is the narrow set of avatar operations the web handler needs.
type Service interface {
	Upload(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error)
	ListUserAvatars(ctx context.Context, userID string) ([]domain.Avatar, error)
}

type Handler struct {
	svc Service
	log *slog.Logger
}

func NewHandler(svc Service, lgr *slog.Logger) *Handler {
	return &Handler{svc: svc, log: lgr}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /upload", h.UploadForm)
	mux.HandleFunc("POST /upload", h.UploadSubmit)
	mux.HandleFunc("GET /gallery/{userID}", h.Gallery)

	return mux
}
