// Package httpx holds HTTP helpers and constants shared by the REST API,
// the web interface and the service endpoints: header names, media types,
// client-facing error texts and a JSON response writer.
package httpx

import (
	"encoding/json"
	"net/http"
)

// Header name and media types used when writing responses.
const (
	ContentType     = "Content-Type"
	ApplicationJson = "application/json"
	TextHTML        = "text/html; charset=utf-8"
)

// Caching headers and the TTL applied to image responses. IfNoneMatch is read
// from the request to answer conditional requests with 304 Not Modified.
const (
	CacheControl  = "Cache-Control"
	ETag          = "ETag"
	ImageCacheTTL = "max-age=86400"
	IfNoneMatch   = "If-None-Match"
)

// Forbiden is the error text returned when a user tries to modify an avatar
// that belongs to somebody else.
const (
	Forbiden = "Forbidden"
)

// Error texts returned to clients in the "error" field of a JSON response.
const (
	InvalidRequest   = "Invalid request"
	MissingXUserID   = "X-User-ID header is required"
	AvatarNotFound   = "Avatar not found"
	ForbiddenDetails = "You can only delete your own avatars"
)

// WriteJSON encodes v as JSON and writes it with the given status code and the
// application/json content type. An encoding error cannot be reported to the
// client because the status line has already been sent, so it is discarded.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set(ContentType, ApplicationJson)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
