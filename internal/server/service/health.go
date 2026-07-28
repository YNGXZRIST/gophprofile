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

type HealthService struct {
	db     pinger
	s3     contextPinger
	broker pinger
	log    *slog.Logger
}
type HealthProp struct {
	DB     pinger
	S3     contextPinger
	Broker pinger
	Log    *slog.Logger
}

func NewHealthService(prop HealthProp) *HealthService {
	return &HealthService{
		db:     prop.DB,
		s3:     prop.S3,
		broker: prop.Broker,
		log:    prop.Log,
	}
}

type ResponseHealth struct {
	StatusDB     string `json:"db"`
	StatusS3     string `json:"s3"`
	StatusBroker string `json:"broker"`
}

func (s *HealthService) HealthCheck(ctx context.Context) ResponseHealth {
	return ResponseHealth{
		StatusDB:     s.pingDB(ctx),
		StatusS3:     s.pingS3(ctx),
		StatusBroker: s.pingBroker(ctx),
	}
}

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
