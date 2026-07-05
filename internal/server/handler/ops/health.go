package ops

import (
	"context"
	"encoding/json"
	"net/http"
)

type ResponseHealth struct {
	StatusDB     string `json:"db"`
	StatusS3     string `json:"s3"`
	StatusBroker string `json:"broker"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	resp := ResponseHealth{}
	ctx := r.Context()
	resp.StatusDB = h.pingDB()
	resp.StatusS3 = h.pingS3(ctx)
	resp.StatusBroker = h.pingBroker()
	w.Header().Set("Content-Type", "application/json")
	bytes, err := json.Marshal(resp)
	if err != nil {
		h.log.Error("Error marshalling response: ", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	if _, err = w.Write(bytes); err != nil {
		h.log.Error("Error writing response: ", err)
	}
}
func (h *Handler) pingDB() string {
	errPing := h.db.Ping()
	if errPing != nil {
		h.log.Error("Error pinging database: ", errPing)
		return "error"
	}
	return "ok"
}
func (h *Handler) pingS3(ctx context.Context) string {
	errPing := h.s3.Ping(ctx)
	if errPing != nil {
		h.log.Error("Error pinging S3: ", errPing)
		return "error"
	}
	return "ok"
}
func (h *Handler) pingBroker() string {
	errPing := h.broker.Ping()
	if errPing != nil {
		h.log.Error("Error pinging broker: ", errPing)
		return "error"
	}
	return "ok"
}
