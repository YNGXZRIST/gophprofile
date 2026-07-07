package web

import (
	"html/template"
	"net/http"

	"gophprofile/internal/domain"
	"gophprofile/internal/server/handler/httpx"
)

var galleryTmpl = template.Must(template.New("gallery").Parse(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Avatars</title></head>
<body>
<h1>Avatars of {{.UserID}}</h1>
{{if .Avatars}}
<ul>
{{range .Avatars}}<li><a href="/api/v1/avatars/{{.ID}}">{{.ID}}</a> — {{.ProcessingStatus}}</li>
{{end}}</ul>
{{else}}
<p>No avatars yet.</p>
{{end}}
</body>
</html>`))

type galleryData struct {
	UserID  string
	Avatars []domain.Avatar
}

func (h *Handler) Gallery(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userID")
	avatars, err := h.svc.ListUserAvatars(r.Context(), userID)
	if err != nil {
		http.Error(w, "failed to load gallery", http.StatusInternalServerError)
		return
	}
	w.Header().Set(httpx.ContentType, httpx.TextHTML)
	_ = galleryTmpl.Execute(w, galleryData{UserID: userID, Avatars: avatars})
}
