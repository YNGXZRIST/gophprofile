package web

import (
	"net/http"

	webfs "gophprofile/web"
)

func (h *Handler) UploadForm(w http.ResponseWriter, r *http.Request) {
	data, err := webfs.StaticFS.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "failed to load page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Handler) UploadSubmit(w http.ResponseWriter, r *http.Request) {}
