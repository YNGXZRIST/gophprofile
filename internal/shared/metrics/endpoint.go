package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var registry = newRegistry()

func newRegistry() *prometheus.Registry {
	r := prometheus.NewRegistry()
	r.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	return r
}

// Handler returns the HTTP handler serving the instruments recorded through
// the meter provider in the Prometheus text format, together with the Go
// runtime and process collectors. It is only useful after InitMetricsProvider
// has run; before that it reports the runtime metrics alone.
func Handler() http.Handler {
	return promhttp.HandlerFor(registry, promhttp.HandlerOpts{Registry: registry})
}

// NewServer builds the HTTP server exposing Handler under /metrics on addr,
// for Prometheus to scrape. The server is returned unstarted, so the caller
// controls its lifecycle: run ListenAndServe in a goroutine and call Shutdown
// on termination.
func NewServer(addr string) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", Handler())

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
