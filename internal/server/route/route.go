package route

import (
	"fmt"
	"gophprofile/internal/shared/deps"
	"net/http"
)

func New(opts ...Option) (http.Handler, error) {
	o, err := deps.Build(opts...)
	if err != nil {
		return nil, fmt.Errorf("new handler: %w", err)
	}
	mux := http.NewServeMux()
	if o.ops != nil {
		mux.HandleFunc("GET /health", o.ops.Health)
	}
	if o.api != nil {
		mux.Handle("/api/v1/", http.StripPrefix("/api/v1", o.api.Routes()))

	}
	if o.web != nil {
		mux.Handle("/web/", http.StripPrefix("/web", o.web.Routes()))
	}

	return mux, nil
}
