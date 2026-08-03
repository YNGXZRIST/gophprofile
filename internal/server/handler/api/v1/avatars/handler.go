// Package avatars implements the /avatars endpoints of the version 1 API:
// uploading an avatar, serving its image, deleting it and reading its metadata.
// The routes are registered relative to the /api/v1 mount point.
package avatars

import (
	"context"
	"gophprofile/internal/domain"
	"io"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// Service is the narrow set of avatar operations this handler needs.
type Service interface {
	Upload(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error)
	Get(ctx context.Context, id string) (*domain.Avatar, error)
	Image(ctx context.Context, id, size string) ([]byte, string, error)
	Delete(ctx context.Context, id string) error
	Metadata(ctx context.Context, id string) (*domain.Avatar, error)
}

// Handler serves the avatar endpoints of the version 1 API.
type Handler struct {
	svc    Service
	log    *slog.Logger
	tracer trace.Tracer
}

// NewHandler returns a Handler that serves avatar requests through svc and
// reports errors to lgr.
func NewHandler(svc Service, lgr *slog.Logger) *Handler {
	return &Handler{
		svc:    svc,
		log:    lgr,
		tracer: otel.Tracer("gophprofile/internal/server/handler/api/v1/avatars"),
	}
}
