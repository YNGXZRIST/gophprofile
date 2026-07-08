package ops

import (
	"encoding/json"
	"net/http"

	"gophprofile/internal/shared/errors/labelerrors"
)

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	report := h.service.HealthCheck(r.Context())
	w.Header().Set("Content-Type", "application/json")
	bytes, err := json.Marshal(report)
	if err != nil {
		h.log.Error("marshal health response", "err", labelerrors.NewLabelError(labelOps+".Health.Marshal", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	status := http.StatusOK
	if !report.Healthy() {
		status = http.StatusServiceUnavailable
	}
	w.WriteHeader(status)
	if _, err = w.Write(bytes); err != nil {
		h.log.Error("write health response", "err", labelerrors.NewLabelError(labelOps+".Health.Write", err))
	}
}
