package avatars

import (
	"errors"
	"net/http"
	"time"

	"gophprofile/internal/domain"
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

func (h *Handler) Metadata(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if len(userID) == 0 {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	id := r.PathValue("id")
	avatar, err := h.svc.Metadata(r.Context(), id)
	if errors.Is(err, domain.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "Avatar not found"})
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if avatar.UserID != userID {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "Avatar not found"})
		return
	}

	thumbnails := make([]thumbnail, 0, len(avatar.ThumbnailKeys))
	for size, key := range avatar.ThumbnailKeys {
		thumbnails = append(thumbnails, thumbnail{Size: size, URL: key})
	}

	writeJSON(w, http.StatusOK, metadataResponse{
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
