package ops

import (
	"encoding/json"
	"gophprofile/internal/shared/logger"
	"log/slog"
	"net/http"
)

// Health handles GET /health. It runs the dependency health checks and writes
// the resulting report as JSON.
// Responds 200 when every dependency is healthy, 503 when at least one is not
// and 500 when the report cannot be encoded.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	report := h.service.HealthCheck(ctx)
	w.Header().Set("Content-Type", "application/json")
	bytes, err := json.Marshal(report)
	if err != nil {
		h.log.ErrorContext(ctx, "marshal health response", slog.Any(logger.Error, err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	status := http.StatusOK
	if !report.Healthy() {
		status = http.StatusServiceUnavailable
	}
	w.WriteHeader(status)
	if _, err = w.Write(bytes); err != nil {
		h.log.ErrorContext(ctx, "write health response", slog.Any(logger.Error, err))
	}
}
