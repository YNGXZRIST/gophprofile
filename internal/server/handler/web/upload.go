package web

import (
	"errors"
	"net/http"

	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
	webfs "gophprofile/web"
)

// UploadForm handles GET /web/upload. It writes the embedded HTML page holding
// the avatar upload form.
// Responds 200 with the page and 500 when the embedded page cannot be read.
func (h *Handler) UploadForm(w http.ResponseWriter, r *http.Request) {
	data, err := webfs.StaticFS.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "failed to load page", http.StatusInternalServerError)
		return
	}
	w.Header().Set(httpx.ContentType, httpx.TextHTML)
	_, _ = w.Write(data)
}

// UploadSubmit handles POST /web/upload. It reads the userId field and the
// image (or file) field from the multipart form, uploads the image and returns
// the created avatar as JSON.
// Responds 201 on success, 400 when the form is invalid, userId is missing, no
// image is supplied or the format is unsupported, 413 when the file exceeds
// domain.MaxAvatarSize and 500 on any other failure.
func (h *Handler) UploadSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(domain.MaxAvatarSize); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	userID := r.FormValue("userId")
	if userID == "" {
		http.Error(w, "userId is required", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		file, header, err = r.FormFile("file")
	}
	if err != nil {
		http.Error(w, "image is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	mimeType := header.Header.Get(httpx.ContentType)
	avatar, err := h.svc.Upload(r.Context(), userID, header.Filename, mimeType, header.Size, file)
	switch {
	case errors.Is(err, domain.ErrFileTooLarge):
		http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
		return
	case errors.Is(err, domain.ErrInvalidContentType):
		http.Error(w, "invalid file format", http.StatusBadRequest)
		return
	case err != nil:
		http.Error(w, "upload failed", http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, uploadResponse{
		ID:     avatar.ID,
		UserID: avatar.UserID,
		Status: avatar.ProcessingStatus,
	})
}

type uploadResponse struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Status string `json:"status"`
}
