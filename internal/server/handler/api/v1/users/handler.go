package users

import (
	"context"
	"gophprofile/internal/domain"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// Service is the narrow set of user-avatar operations this handler needs.
type Service interface {
	GetUserAvatar(ctx context.Context, userID string) (*domain.Avatar, error)
	ListUserAvatars(ctx context.Context, userID string) ([]domain.Avatar, error)
	DeleteUserAvatar(ctx context.Context, userID string) error
}

type Handler struct {
	svc    Service
	tracer trace.Tracer
	log    *slog.Logger
}

func NewHandler(svc Service, lgr *slog.Logger) *Handler {
	return &Handler{
		svc:    svc,
		log:    lgr,
		tracer: otel.Tracer("gophprofile/internal/server/handler/user"),
	}
}
