package users

import (
	"errors"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
	"gophprofile/internal/server/middleware"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func (h *Handler) Avatar(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Avatar")
	userID := r.PathValue("userID")
	span.SetAttributes(attribute.String("user.id", userID))
	avatar, err := h.svc.GetUserAvatar(ctx, userID)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteJSON(w, http.StatusNotFound, errorResponse{Error: httpx.AvatarNotFound})
		return
	case err != nil:
		span.RecordError(err)
		span.SetStatus(codes.Error, "error getting user avatar")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toResponse(avatar))
}

func (h *Handler) DeleteAvatar(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "DeleteAvatar")

	callerID, _ := ctx.Value(middleware.CtxXUserID).(string)
	if callerID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.MissingXUserID})
		return
	}
	userID := r.PathValue("userID")
	span.SetAttributes(attribute.String("user.id", userID))
	span.SetAttributes(attribute.String("caller.id", callerID))
	if callerID != userID {
		httpx.WriteJSON(w, http.StatusForbidden, errorResponse{Error: httpx.Forbiden, Details: httpx.ForbiddenDetails})
		return
	}
	err := h.svc.DeleteUserAvatar(r.Context(), userID)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteJSON(w, http.StatusNotFound, errorResponse{Error: httpx.AvatarNotFound})
		return
	case err != nil:
		span.RecordError(err)
		span.SetStatus(codes.Error, "error deleting user avatar")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
