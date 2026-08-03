// Package users implements the /users endpoints of the version 1 API, exposing
// the avatars that belong to a particular user. The routes are registered
// relative to the /api/v1 mount point.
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

// Handler serves the user-avatar endpoints of the version 1 API.
type Handler struct {
	svc    Service
	tracer trace.Tracer
	log    *slog.Logger
}

// NewHandler returns a Handler that serves user-avatar requests through svc and
// reports errors to lgr.
func NewHandler(svc Service, lgr *slog.Logger) *Handler {
	return &Handler{
		svc:    svc,
		log:    lgr,
		tracer: otel.Tracer("gophprofile/internal/server/handler/user"),
	}
}
