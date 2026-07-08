package users

import (
	"net/http"

	"gophprofile/internal/server/handler/httpx"
)

func (h *Handler) Avatars(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userID")
	avatars, err := h.svc.ListUserAvatars(r.Context(), userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	items := make([]avatarResponse, 0, len(avatars))
	for i := range avatars {
		items = append(items, toResponse(&avatars[i]))
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}
