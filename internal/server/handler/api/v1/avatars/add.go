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

type addResponse struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type errorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
	MaxSize int64  `json:"max_size,omitempty"`
}

// Attribute keys used for tracing spans and structured log records emitted by
// the avatar handlers.
const (
	AttrFileMimeType = "file.mime_type"
	AttrFileSize     = "file.size"
	AttrUserID       = "user.id"
)

// Add handles POST /api/v1/avatars. It reads the image from a multipart form
// field named file (or image), uploads it through the avatar service and
// returns the created avatar with its processing status.
// Responds 201 on success, 400 when the X-User-ID header is missing, the form
// cannot be parsed, no file is supplied or the format is unsupported,
// 413 when the file exceeds domain.MaxAvatarSize and 500 on any other failure.
func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Add")
	defer span.End()
	userID := r.Header.Get("X-User-ID")
	if len(userID) == 0 {
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.MissingXUserID})
		return
	}
	span.SetAttributes(attribute.String(AttrUserID, userID))
	if err := r.ParseMultipartForm(domain.MaxAvatarSize); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "error parsing multipart form")
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.InvalidRequest})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		file, header, err = r.FormFile("image")
	}
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.InvalidRequest, Details: "file is required"})
		return
	}
	defer file.Close()

	mimeType := header.Header.Get(httpx.ContentType)
	span.SetAttributes(
		attribute.String(AttrFileMimeType, mimeType),
		attribute.Int64(AttrFileSize, header.Size),
	)
	h.log.InfoContext(ctx, "uploading avatar",
		slog.String(AttrUserID, userID),
		slog.Int64(AttrFileSize, header.Size),
		slog.String(AttrFileMimeType, mimeType),
	)
	avatar, err := h.svc.Upload(ctx, userID, header.Filename, mimeType, header.Size, file)
	switch {
	case errors.Is(err, domain.ErrFileTooLarge):
		httpx.WriteJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "File too large", MaxSize: domain.MaxAvatarSize})
		return
	case errors.Is(err, domain.ErrInvalidContentType):
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "Invalid file format", Details: "Supported formats: jpeg, png, webp"})
		return
	case err != nil:
		span.RecordError(err)
		span.SetStatus(codes.Error, "upload failed")
		h.log.ErrorContext(ctx, "avatar upload failed",
			slog.String(AttrUserID, userID),
			slog.String(AttrFileMimeType, mimeType),
			slog.Int64(AttrFileSize, header.Size),
			slog.Any(logger.Error, err),
		)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, addResponse{
		ID:        avatar.ID,
		UserID:    avatar.UserID,
		URL:       "/api/v1/avatars/" + avatar.ID,
		Status:    apiStatus(avatar.ProcessingStatus),
		CreatedAt: avatar.CreatedAt,
	})
}

func apiStatus(processingStatus string) string {
	switch processingStatus {
	case domain.StatusReady, domain.StatusSuccess:
		return domain.StatusReady
	case domain.StatusFailed:
		return domain.StatusFailed
	default:
		return domain.StatusProcessing
	}
}
