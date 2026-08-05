package app

import (
	"context"
	"fmt"
	"gophprofile/internal/repository"
	"gophprofile/internal/server/config"
	v1 "gophprofile/internal/server/handler/api/v1"
	"gophprofile/internal/server/handler/ops"
	"gophprofile/internal/server/handler/web"
	"gophprofile/internal/server/route"
	"gophprofile/internal/server/service"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/db/trmanager"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/logger"
	"gophprofile/internal/shared/metrics"
	"gophprofile/internal/shared/s3"
	"gophprofile/migrations"
	"log/slog"
	"net/http"
	"os"
)

type appDeps struct {
	cfg             *config.Flags
	log             *slog.Logger
	db              *conn.DB
	s3              *s3.Client
	broker          *broker.Broker
	metricsServer   *http.Server
	shutdownTracer  func(context.Context) error
	shutdownLogger  func(context.Context) error
	shutdownMetrics func(context.Context) error
}

func (d *appDeps) checkAndSetLogger() {
	if d.log != nil {
		return
	}
	d.log = initLogger()
}
func (d *appDeps) checkAndSetDB() error {
	if d.db != nil {
		return nil
	}
	db, errDB := initDB(d.cfg.DatabaseDSN)
	if errDB != nil {
		return errDB
	}
	d.db = db
	return nil
}
func (d *appDeps) checkAndSetS3() {
	if d.s3 != nil {
		return
	}
	d.s3 = initS3(d.cfg.S3)
}
func (d *appDeps) checkAndSetBroker() error {
	if d.broker != nil {
		return nil
	}
	br, errB := initBroker(d.cfg.RabbitMQURL)
	if errB != nil {
		return errB
	}
	d.broker = br
	return nil
}
func (d *appDeps) checkAndSetMetricsServer() {
	if d.metricsServer != nil {
		return
	}
	d.metricsServer = metrics.NewServer(d.cfg.MetricsAddr)
}
func (d *appDeps) migrate() error {
	return migrations.Migrate(d.cfg.DatabaseDSN)
}

func initLogger() *slog.Logger {
	logger := slog.New(&logger.TraceHandler{Handler: slog.NewJSONHandler(os.Stdout, nil)})
	return logger
}
func initDB(dsn string) (*conn.DB, error) {
	dbConfig := conn.NewCfg(dsn)
	newConn, err := conn.NewConn(dbConfig)
	if err != nil {
		return nil, labelerrors.NewLabelError(labelApp+".InitDB", fmt.Errorf("error creating database connection: %w", err))
	}
	return newConn, nil
}
func initS3(cfg s3.Config) *s3.Client {
	client := s3.NewClient(cfg)
	return client
}
func initBroker(url string) (*broker.Broker, error) {
	br, err := broker.NewBroker(url)
	if err != nil {
		return nil, labelerrors.NewLabelError(labelApp+".InitBroker", fmt.Errorf("error creating broker: %w", err))
	}
	return br, nil
}
func (d *appDeps) initServer() (*http.Server, error) {
	avatarService := d.initAvatarService()
	router, err := route.New(
		route.WithAPIV1(v1.NewHandler(avatarService, d.log)),
		route.WithWeb(web.NewHandler(avatarService, d.log)),
		route.WithOps(ops.NewHandler(d.initHealthService(), d.log)),
	)
	if err != nil {
		return nil, labelerrors.NewLabelError(labelApp+".InitServer", err)
	}
	return &http.Server{
		Addr:    d.cfg.ServerAddr,
		Handler: router,
	}, nil
}
func (d *appDeps) initHealthService() *service.HealthService {
	return service.NewHealthService(service.HealthProp{
		DB:     d.db,
		S3:     d.s3,
		Broker: d.broker,
		Log:    d.log,
	})
}
func (d *appDeps) initAvatarService() *service.AvatarService {
	repo := d.initAvatarRepository()
	outbox := d.initOutboxRepository()
	txManager := d.initTransactionManager()
	return service.NewAvatarService(service.AvatarProp{
		Repository: repo,
		Outbox:     outbox,
		S3:         d.s3,
		Log:        d.log,
		TxManager:  txManager,
	})
}
func (d *appDeps) initAvatarRepository() *repository.AvatarRepository {
	return repository.NewAvatarRepository(d.db)
}
func (d *appDeps) initOutboxRepository() *repository.OutboxRepository {
	return repository.NewOutboxRepository(d.db)
}
func (d *appDeps) initTransactionManager() *trmanager.Manager {
	return trmanager.NewManager(d.db)
}
