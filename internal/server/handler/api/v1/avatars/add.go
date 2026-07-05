package avatars

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"gophprofile/internal/domain"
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
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if err := r.ParseMultipartForm(domain.MaxAvatarSize); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "Invalid request"})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		file, header, err = r.FormFile("image")
	}
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "Invalid request", Details: "file is required"})
		return
	}
	defer file.Close()

	mimeType := header.Header.Get("Content-Type")
	avatar, err := h.svc.Upload(r.Context(), userID, header.Filename, mimeType, header.Size, file)
	switch {
	case errors.Is(err, domain.ErrFileTooLarge):
		writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "File too large", MaxSize: domain.MaxAvatarSize})
		return
	case errors.Is(err, domain.ErrInvalidContentType):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "Invalid file format", Details: "Supported formats: jpeg, png, webp"})
		return
	case err != nil:
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, addResponse{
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
		return "ready"
	case domain.StatusFailed:
		return "failed"
	default:
		return "processing"
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
