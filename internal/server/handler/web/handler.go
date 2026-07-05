package web

import "net/http"

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /upload", h.UploadForm)
	mux.HandleFunc("POST /upload", h.UploadSubmit)
	mux.HandleFunc("GET /gallery/{userID}", h.Gallery)

	return mux
}
