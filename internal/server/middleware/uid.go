// Package middleware provides the HTTP middlewares of the avatar server, such
// as propagating the caller identity supplied by the upstream gateway into the
// request context.
package middleware

import (
	"context"
	"net/http"
)

// CtxXUserID is the context key under which WithXUserID stores the caller
// identity, and the name of the header it is read from.
const CtxXUserID = "X-User-ID"

// WithXUserID copies the X-User-ID request header into the request context so
// that handlers and services downstream can identify the caller without
// touching the headers again.
//
// It performs no authentication and rejects nothing: when the header is absent
// the context simply carries an empty identity, and it is up to the handlers to
// treat that as unauthorized. Trusting the header assumes an upstream gateway
// sets it and strips any client-supplied value.
func WithXUserID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		ctx := context.WithValue(r.Context(), CtxXUserID, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
