package users

import (
	"errors"
	"net/http"

	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
	"gophprofile/internal/server/middleware"
)

func (h *Handler) Avatar(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userID")
	avatar, err := h.svc.GetUserAvatar(r.Context(), userID)
	if errors.Is(err, domain.ErrNotFound) {
		httpx.WriteJSON(w, http.StatusNotFound, errorResponse{Error: httpx.AvatarNotFound})
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toResponse(avatar))
}

func (h *Handler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {
	callerID, _ := r.Context().Value(middleware.CtxXUserID).(string)
	if callerID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.MissingXUserID})
		return
	}
	userID := r.PathValue("userID")
	if callerID != userID {
		httpx.WriteJSON(w, http.StatusForbidden, errorResponse{Error: httpx.Forbiden, Details: httpx.ForbiddenDetails})
		return
	}
	err := h.svc.DeleteUserAvatar(r.Context(), userID)
	if errors.Is(err, domain.ErrNotFound) {
		httpx.WriteJSON(w, http.StatusNotFound, errorResponse{Error: httpx.AvatarNotFound})
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
