package route

import (
	"errors"
	v1 "gophprofile/internal/server/handler/api/v1"
	"gophprofile/internal/server/handler/ops"
	"gophprofile/internal/server/handler/web"
	"gophprofile/internal/shared/deps"
)

// Opt gathers the handlers New mounts on the router. Its fields are filled in
// by the Option functions and any of them may stay empty, in which case the
// corresponding routes are not registered.
type Opt struct {
	api *v1.Handler
	web *web.Handler
	ops *ops.Handler
}

// Option configures the set of handlers passed to New. Options are applied in
// order and an option that rejects its argument aborts the construction of the
// router with that error.
type Option = deps.Option[Opt]

// WithAPIV1 mounts the JSON API handler under the /api/v1 prefix, which is
// stripped before the handler sees the request. Without this option the API
// routes are absent and such requests get a 404. Passing a nil handler is
// rejected with an error.
func WithAPIV1(h *v1.Handler) Option {
	return func(o *Opt) error {
		if h == nil {
			return errors.New("api v1 handler is nil")
		}
		o.api = h
		return nil
	}
}

// WithWeb mounts the browser-facing handler under the /web prefix, which is
// stripped before the handler sees the request. Without this option the web
// pages are not served and such requests get a 404. Passing a nil handler is
// rejected with an error.
func WithWeb(h *web.Handler) Option {
	return func(o *Opt) error {
		if h == nil {
			return errors.New("web handler is nil")
		}
		o.web = h
		return nil
	}
}

// WithOps registers the operational handler, which serves the GET /health probe
// used by orchestrators and load balancers. Without this option no health
// endpoint exists and readiness checks fail with a 404. Passing a nil handler is
// rejected with an error.
func WithOps(h *ops.Handler) Option {
	return func(o *Opt) error {
		if h == nil {
			return errors.New("ops handler is nil")
		}
		o.ops = h
		return nil
	}
}
