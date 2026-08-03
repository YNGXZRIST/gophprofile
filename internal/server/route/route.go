// Package route builds the HTTP routing tree of the server: it mounts the
// operational, JSON API and web handlers on their prefixes and wraps the whole
// mux in OpenTelemetry instrumentation.
package route

import (
	"fmt"
	"gophprofile/internal/shared/deps"
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// New assembles the root HTTP handler from the supplied handlers.
//
// Every handler is optional: the ops handler adds the GET /health probe, the
// API handler is mounted under /api/v1 and the web handler under /web, each
// with its prefix stripped before dispatching. Omitted handlers simply leave
// their routes unregistered, so requests to them end up as 404.
//
// The result is wrapped in OpenTelemetry instrumentation that records read and
// write events; the health probe is excluded from tracing to keep the polling
// traffic out of the traces. An option that rejects its argument makes New
// return a wrapped error and no handler.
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
	return otelhttp.NewHandler(mux, "http",
		otelhttp.WithMessageEvents(otelhttp.ReadEvents, otelhttp.WriteEvents),
		otelhttp.WithFilter(func(r *http.Request) bool {
			return r.URL.Path != "/health"
		})), nil
}
