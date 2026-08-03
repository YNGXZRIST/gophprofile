package v1

import (
	"gophprofile/internal/server/middleware"
	"net/http"
)

// Routes builds the version 1 API router and wraps it with the X-User-ID
// middleware. It serves POST /avatars, GET /avatars/{id},
// DELETE /avatars/{id}, GET /avatars/{id}/metadata,
// GET /users/{userID}/avatar, DELETE /users/{userID}/avatar and
// GET /users/{userID}/avatars, all relative to the /api/v1 mount point.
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
