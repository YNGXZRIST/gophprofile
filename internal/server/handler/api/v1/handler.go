package v1

import (
	"gophprofile/internal/server/handler/api/v1/avatars"
	"gophprofile/internal/server/handler/api/v1/users"
	"gophprofile/internal/server/service"
)

type Handler struct {
	avatars *avatars.Handler
	users   *users.Handler
}

func NewHandler(serv *service.AvatarService) *Handler {
	return &Handler{
		avatars: avatars.NewHandler(serv),
		users:   users.NewHandler(serv),
	}
}
