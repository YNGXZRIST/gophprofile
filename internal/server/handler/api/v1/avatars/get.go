package avatars

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
	"gophprofile/internal/shared/logger"
	"log/slog"
	"net/http"

	"go.opentelemetry.io/otel/codes"
)

// Get handles GET /api/v1/avatars/{id}. It writes the avatar image bytes and
// accepts an optional size query parameter (for example 100x100 or 300x300) to
// request a thumbnail instead of the original. The response carries an ETag and
// a Cache-Control header.
// Responds 200 with the image, 304 when If-None-Match matches the current ETag,
// 404 when the avatar does not exist and 500 on any other failure.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Get")
	defer span.End()
	id := r.PathValue("id")
	size := r.URL.Query().Get("size")

	data, contentType, err := h.svc.Image(ctx, id, size)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteJSON(w, http.StatusNotFound, errorResponse{Error: httpx.AvatarNotFound})
		return
	case err != nil:
		span.RecordError(err)
		span.SetStatus(codes.Error, "get image failed")
		h.log.ErrorContext(ctx, "get image failed",
			slog.Any(AttrID, id),
			slog.Any(logger.Error, err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	sum := sha256.Sum256(data)
	etag := `"` + hex.EncodeToString(sum[:]) + `"`
	if r.Header.Get(httpx.IfNoneMatch) == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set(httpx.ContentType, contentType)
	w.Header().Set(httpx.CacheControl, httpx.ImageCacheTTL)
	w.Header().Set(httpx.ETag, etag)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
