package avatars

import (
	"errors"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
	"gophprofile/internal/server/middleware"
	"gophprofile/internal/shared/logger"
	"log/slog"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// AttrID is the attribute key carrying the avatar identifier in tracing spans
// and structured log records.
const (
	AttrID = "id"
)

// Delete handles DELETE /api/v1/avatars/{id}. It removes the avatar only when
// the caller identified by the X-User-ID header owns it.
// Responds 204 on success, 400 when the X-User-ID header is missing,
// 403 when the avatar belongs to another user, 404 when it does not exist and
// 500 on any other failure.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Delete")
	defer span.End()
	userID, _ := ctx.Value(middleware.CtxXUserID).(string)
	if userID == "" {
		span.SetStatus(codes.Error, "User ID required")
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.MissingXUserID})
		return
	}
	id := r.PathValue("id")
	span.SetAttributes(attribute.String("avatar.id", id))
	avatar, err := h.svc.Get(ctx, id)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteJSON(w, http.StatusNotFound, errorResponse{Error: httpx.AvatarNotFound})
		return
	case err != nil:
		span.RecordError(err)
		span.SetStatus(codes.Error, "svc get failed")
		h.log.ErrorContext(ctx, "avatar delete failed",
			slog.String(AttrUserID, userID),
			slog.Any(logger.Error, err),
		)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if avatar.UserID != userID {
		httpx.WriteJSON(w, http.StatusForbidden, errorResponse{Error: httpx.Forbiden, Details: httpx.ForbiddenDetails})
		return
	}
	if err = h.svc.Delete(ctx, id); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "svc delete failed")
		h.log.ErrorContext(ctx, "avatar delete failed",
			slog.String(AttrUserID, userID),
			slog.String(AttrID, id),
			slog.Any(logger.Error, err),
		)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
