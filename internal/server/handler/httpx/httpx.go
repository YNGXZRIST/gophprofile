package httpx

import (
	"encoding/json"
	"net/http"
)

const (
	ContentType     = "Content-Type"
	ApplicationJson = "application/json"
	TextHTML        = "text/html; charset=utf-8"
)

const (
	CacheControl  = "Cache-Control"
	ETag          = "ETag"
	ImageCacheTTL = "max-age=86400"
	IfNoneMatch   = "If-None-Match"
)
const (
	Forbiden = "Forbidden"
)

const (
	InvalidRequest   = "Invalid request"
	MissingXUserID   = "X-User-ID header is required"
	AvatarNotFound   = "Avatar not found"
	ForbiddenDetails = "You can only delete your own avatars"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set(ContentType, ApplicationJson)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
