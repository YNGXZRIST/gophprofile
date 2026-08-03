package avatars

import (
	"errors"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
	"gophprofile/internal/shared/logger"
	"log/slog"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

type dimensions struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type thumbnail struct {
	Size string `json:"size"`
	URL  string `json:"url"`
}

type metadataResponse struct {
	ID         string      `json:"id"`
	UserID     string      `json:"user_id"`
	FileName   string      `json:"file_name"`
	MimeType   string      `json:"mime_type"`
	Size       int64       `json:"size"`
	Dimensions dimensions  `json:"dimensions"`
	Thumbnails []thumbnail `json:"thumbnails"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// Metadata handles GET /api/v1/avatars/{id}/metadata. It returns the stored
// avatar attributes as JSON: file name, MIME type, size, dimensions, the
// available thumbnails and the creation and update timestamps.
// Responds 200 on success, 404 when the avatar does not exist and 500 on any
// other failure.
func (h *Handler) Metadata(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Metadata")
	defer span.End()
	id := r.PathValue("id")
	span.SetAttributes(attribute.String("avatar.id", id))
	avatar, err := h.svc.Metadata(ctx, id)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteJSON(w, http.StatusNotFound, errorResponse{Error: httpx.AvatarNotFound})
		return
	case err != nil:
		span.RecordError(err)
		span.SetStatus(codes.Error, "svc getMetadata got failed")
		h.log.ErrorContext(ctx, "svc getMetadata got failed",
			slog.String(AttrID, id),
			slog.Any(logger.Error, err),
		)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	thumbnails := make([]thumbnail, 0, len(avatar.ThumbnailKeys))
	for size, key := range avatar.ThumbnailKeys {
		thumbnails = append(thumbnails, thumbnail{Size: size, URL: key})
	}

	httpx.WriteJSON(w, http.StatusOK, metadataResponse{
		ID:         avatar.ID,
		UserID:     avatar.UserID,
		FileName:   avatar.FileName,
		MimeType:   avatar.MimeType,
		Size:       avatar.SizeBytes,
		Dimensions: dimensions{Width: intValue(avatar.Width), Height: intValue(avatar.Height)},
		Thumbnails: thumbnails,
		CreatedAt:  avatar.CreatedAt,
		UpdatedAt:  avatar.UpdatedAt,
	})
}

func intValue(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}
