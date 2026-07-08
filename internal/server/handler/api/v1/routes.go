package v1

import (
	"net/http"

	"gophprofile/internal/server/middleware"
)

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /avatars", h.avatars.Add)
	mux.HandleFunc("GET /avatars/{id}", h.avatars.Get)
	mux.HandleFunc("DELETE /avatars/{id}", h.avatars.Delete)
	mux.HandleFunc("GET /avatars/{id}/metadata", h.avatars.Metadata)

	mux.HandleFunc("GET /users/{userID}/avatar", h.users.Avatar)
	mux.HandleFunc("DELETE /users/{userID}/avatar", h.users.DeleteAvatar)
	mux.HandleFunc("GET /users/{userID}/avatars", h.users.Avatars)

	return middleware.WithXUserID(mux)
}
