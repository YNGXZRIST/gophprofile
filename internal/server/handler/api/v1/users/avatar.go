package users

import (
	"errors"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/api/v1/avatars"
	"gophprofile/internal/server/handler/httpx"
	"gophprofile/internal/server/middleware"
	"gophprofile/internal/shared/logger"
	"log/slog"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

const (
	AttrCallerId = "caller.id"
)

func (h *Handler) Avatar(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Avatar")
	defer span.End()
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
	defer span.End()
	callerID, _ := ctx.Value(middleware.CtxXUserID).(string)
	if callerID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.MissingXUserID})
		return
	}
	userID := r.PathValue("userID")
	span.SetAttributes(
		attribute.String(avatars.AttrUserID, userID),
		attribute.String(AttrCallerId, callerID),
	)
	if callerID != userID {
		httpx.WriteJSON(w, http.StatusForbidden, errorResponse{Error: httpx.Forbiden, Details: httpx.ForbiddenDetails})
		return
	}
	err := h.svc.DeleteUserAvatar(ctx, userID)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteJSON(w, http.StatusNotFound, errorResponse{Error: httpx.AvatarNotFound})
		return
	case err != nil:
		span.RecordError(err)
		span.SetStatus(codes.Error, "error deleting user avatar")
		h.log.ErrorContext(ctx, "error deleting user avatar",
			slog.Any(logger.Error, err),
			slog.String(AttrCallerId, callerID),
			slog.String(avatars.AttrUserID, userID),
		)

		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
