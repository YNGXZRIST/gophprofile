// Package v1 wires the version 1 JSON API of the avatar service. It is mounted
// at /api/v1/ with the prefix stripped, so the routes it declares are relative
// to that prefix.
package v1

import (
	"gophprofile/internal/server/handler/api/v1/avatars"
	"gophprofile/internal/server/handler/api/v1/users"
	"gophprofile/internal/server/service"
	"log/slog"
)

// Handler groups the version 1 API sub-handlers and exposes them as a single
// http.Handler through Routes.
type Handler struct {
	avatars *avatars.Handler
	users   *users.Handler
}

// NewHandler returns a Handler backed by the given avatar service and logger.
func NewHandler(serv *service.AvatarService, lgr *slog.Logger) *Handler {
	return &Handler{
		avatars: avatars.NewHandler(serv, lgr),
		users:   users.NewHandler(serv, lgr),
	}
}
