package route

import (
	"errors"
	v1 "gophprofile/internal/server/handler/api/v1"
	"gophprofile/internal/server/handler/ops"
	"gophprofile/internal/server/handler/web"
	"gophprofile/internal/shared/deps"
)

type Opt struct {
	api *v1.Handler
	web *web.Handler
	ops *ops.Handler
}

type Option = deps.Option[Opt]

func WithAPIV1(h *v1.Handler) Option {
	return func(o *Opt) error {
		if h == nil {
			return errors.New("api v1 handler is nil")
		}
		o.api = h
		return nil
	}
}

func WithWeb(h *web.Handler) Option {
	return func(o *Opt) error {
		if h == nil {
			return errors.New("web handler is nil")
		}
		o.web = h
		return nil
	}
}

func WithOps(h *ops.Handler) Option {
	return func(o *Opt) error {
		if h == nil {
			return errors.New("ops handler is nil")
		}
		o.ops = h
		return nil
	}
}
