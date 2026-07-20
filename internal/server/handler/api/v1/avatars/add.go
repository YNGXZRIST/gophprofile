package avatars

import (
	"errors"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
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

func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	ctx, span := h.tracer.Start(r.Context(), "Add")
	defer span.End()
	userID := r.Header.Get("X-User-ID")
	if len(userID) == 0 {
		span.SetAttributes(attribute.String("reject.reason", "missing_uid"))
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.MissingXUserID})
		return
	}
	span.SetAttributes(attribute.String("user.id", userID))
	if err := r.ParseMultipartForm(domain.MaxAvatarSize); err != nil {
		span.SetAttributes(attribute.String("reject.reason", "parse_error"))
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.InvalidRequest})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		file, header, err = r.FormFile("image")
	}
	if err != nil {
		span.SetAttributes(attribute.String("reject.reason", "missing_file"))
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.InvalidRequest, Details: "file is required"})
		return
	}
	defer file.Close()

	mimeType := header.Header.Get("Content-Type")
	span.SetAttributes(
		attribute.String("file.mime_type", mimeType),
		attribute.Int64("file.size", header.Size),
	)

	avatar, err := h.svc.Upload(ctx, userID, header.Filename, mimeType, header.Size, file)
	switch {
	case errors.Is(err, domain.ErrFileTooLarge):
		span.SetAttributes(attribute.String("reject.reason", "file_too_large"))
		httpx.WriteJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "File too large", MaxSize: domain.MaxAvatarSize})
		return
	case errors.Is(err, domain.ErrInvalidContentType):
		span.SetAttributes(attribute.String("reject.reason", "invalid_content_type"))
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "Invalid file format", Details: "Supported formats: jpeg, png, webp"})
		return
	case err != nil:
		span.RecordError(err)
		span.SetStatus(codes.Error, "upload failed")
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
