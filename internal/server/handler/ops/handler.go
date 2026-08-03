// Package ops implements the operational endpoints of the service, currently
// the liveness and readiness probe served at /health.
package ops

import (
	"gophprofile/internal/server/service"
	"log/slog"
)

const labelOps = "Handler.Ops"

// Handler serves the operational endpoints of the service.
type Handler struct {
	service *service.HealthService
	log     *slog.Logger
}

// NewHandler returns a Handler that reports health through the given service
// and logs failures to log.
func NewHandler(service *service.HealthService, log *slog.Logger) *Handler {
	return &Handler{
		service: service,
		log:     log,
	}
}
