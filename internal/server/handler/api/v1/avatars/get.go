package avatars

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	size := r.URL.Query().Get("size")

	data, contentType, err := h.svc.Image(r.Context(), id, size)
	if errors.Is(err, domain.ErrNotFound) {
		httpx.WriteJSON(w, http.StatusNotFound, errorResponse{Error: httpx.AvatarNotFound})
		return
	}
	if err != nil {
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
