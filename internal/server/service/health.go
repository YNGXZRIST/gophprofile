package service

import (
	"context"
	"gophprofile/internal/shared/logger"
	"log/slog"
)

const (
	statusOK    = "ok"
	statusError = "error"
)

type pinger interface {
	Ping() error
}

type contextPinger interface {
	Ping(ctx context.Context) error
}

// HealthService reports whether the infrastructure the server depends on is
// reachable: the PostgreSQL database, the S3 object storage and the RabbitMQ
// broker.
type HealthService struct {
	db     pinger
	s3     contextPinger
	broker pinger
	log    *slog.Logger
}

// HealthProp carries the dependencies probed by a HealthService together with
// the logger used to report failed probes. All of them are mandatory.
type HealthProp struct {
	DB     pinger
	S3     contextPinger
	Broker pinger
	Log    *slog.Logger
}

// NewHealthService returns a HealthService probing the given dependencies.
// It only stores them and performs no check at construction time.
func NewHealthService(prop HealthProp) *HealthService {
	return &HealthService{
		db:     prop.DB,
		s3:     prop.S3,
		broker: prop.Broker,
		log:    prop.Log,
	}
}

// ResponseHealth is the JSON payload of the health endpoint. Each field holds
// the outcome of one probe, either "ok" or "error".
type ResponseHealth struct {
	StatusDB     string `json:"db"`
	StatusS3     string `json:"s3"`
	StatusBroker string `json:"broker"`
}

// HealthCheck pings the database, the object storage and the broker and reports
// the outcome of each probe. It never returns an error: a failing dependency is
// logged with the context and reflected as an "error" status in the result, so a
// single broken component does not hide the state of the others.
func (s *HealthService) HealthCheck(ctx context.Context) ResponseHealth {
	return ResponseHealth{
		StatusDB:     s.pingDB(ctx),
		StatusS3:     s.pingS3(ctx),
		StatusBroker: s.pingBroker(ctx),
	}
}

// Healthy reports whether every probed dependency answered successfully, which
// is what the handler uses to decide between a 200 and a 503 response.
func (r ResponseHealth) Healthy() bool {
	return r.StatusDB == statusOK && r.StatusS3 == statusOK && r.StatusBroker == statusOK
}
func (s *HealthService) pingDB(ctx context.Context) string {
	errPing := s.db.Ping()
	if errPing != nil {
		s.log.ErrorContext(ctx, "ping database", slog.Any(logger.Error, errPing))
		return statusError
	}
	return statusOK
}
func (s *HealthService) pingS3(ctx context.Context) string {
	errPing := s.s3.Ping(ctx)
	if errPing != nil {
		s.log.ErrorContext(ctx, "ping s3", slog.Any(logger.Error, errPing))
		return statusError
	}
	return statusOK
}
func (s *HealthService) pingBroker(ctx context.Context) string {
	errPing := s.broker.Ping()
	if errPing != nil {
		s.log.ErrorContext(ctx, "ping broker", slog.Any(logger.Error, errPing))
		return statusError
	}
	return statusOK
}
