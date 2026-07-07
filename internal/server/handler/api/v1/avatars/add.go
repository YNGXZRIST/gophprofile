package avatars

import (
	"errors"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
	"net/http"
	"time"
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
	userID := r.Header.Get("X-User-ID")
	if len(userID) == 0 {
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: httpx.MissingXUserID})
		return
	}
	if err := r.ParseMultipartForm(domain.MaxAvatarSize); err != nil {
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

	mimeType := header.Header.Get("Content-Type")
	avatar, err := h.svc.Upload(r.Context(), userID, header.Filename, mimeType, header.Size, file)
	switch {
	case errors.Is(err, domain.ErrFileTooLarge):
		httpx.WriteJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "File too large", MaxSize: domain.MaxAvatarSize})
		return
	case errors.Is(err, domain.ErrInvalidContentType):
		httpx.WriteJSON(w, http.StatusBadRequest, errorResponse{Error: "Invalid file format", Details: "Supported formats: jpeg, png, webp"})
		return
	case err != nil:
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
