package ops

import (
	"gophprofile/internal/server/service"
	"log/slog"
)

const labelOps = "Handler.Ops"

type Handler struct {
	service *service.HealthService
	log     *slog.Logger
}

func NewHandler(service *service.HealthService, log *slog.Logger) *Handler {
	return &Handler{
		service: service,
		log:     log,
	}
}
