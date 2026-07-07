package middleware

import (
	"context"
	"net/http"
)

const CtxXUserID = "X-User-ID"

func WithXUserID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		ctx := context.WithValue(r.Context(), CtxXUserID, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
