package avatars

import (
	"context"
	"gophprofile/internal/domain"
	"io"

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

type Handler struct {
	svc    Service
	tracer trace.Tracer
}

func NewHandler(svc Service) *Handler {
	return &Handler{
		svc:    svc,
		tracer: otel.Tracer("gophprofile/internal/server/handler/api/v1/avatars"),
	}
}
