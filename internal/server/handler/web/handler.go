// Package web serves the browser-facing HTML pages of the service: the upload
// form and the per-user avatar gallery. It is mounted at /web/ with the prefix
// stripped, so the routes it declares are relative to that prefix.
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

// Handler serves the HTML pages of the service.
type Handler struct {
	svc Service
	log *slog.Logger
}

// NewHandler returns a Handler that serves web requests through svc and reports
// errors to lgr.
func NewHandler(svc Service, lgr *slog.Logger) *Handler {
	return &Handler{svc: svc, log: lgr}
}

// Routes builds the web router. It serves GET /upload, POST /upload and
// GET /gallery/{userID}, all relative to the /web mount point.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /upload", h.UploadForm)
	mux.HandleFunc("POST /upload", h.UploadSubmit)
	mux.HandleFunc("GET /gallery/{userID}", h.Gallery)

	return mux
}
