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

// AttrCallerId is the attribute key carrying the identifier of the caller taken
// from the X-User-ID header in tracing spans and structured log records.
const (
	AttrCallerId = "caller.id"
)

// Avatar handles GET /api/v1/users/{userID}/avatar. It returns the current
// avatar of the user as JSON.
// Responds 200 on success, 404 when the user has no avatar and 500 on any other
// failure.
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

// DeleteAvatar handles DELETE /api/v1/users/{userID}/avatar. It removes the
// current avatar of the user, and only the owner may do so: the X-User-ID
// header must match the userID path segment.
// Responds 204 on success, 400 when the X-User-ID header is missing,
// 403 when the caller is a different user, 404 when the user has no avatar and
// 500 on any other failure.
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
