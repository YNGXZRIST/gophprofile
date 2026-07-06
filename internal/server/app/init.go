package app

import (
	"fmt"
	"gophprofile/internal/server/config"
	v1 "gophprofile/internal/server/handler/api/v1"
	"gophprofile/internal/server/handler/ops"
	"gophprofile/internal/server/handler/web"
	"gophprofile/internal/server/repository"
	"gophprofile/internal/server/route"
	"gophprofile/internal/server/service"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/s3"
	"gophprofile/migrations"
	"log/slog"
	"net/http"
	"os"
)

type appDeps struct {
	cfg    *config.Flags
	log    *slog.Logger
	db     *conn.DB
	s3     *s3.Client
	broker *broker.Broker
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
func (d *appDeps) migrate() error {
	return migrations.Migrate(d.cfg.DatabaseDSN)
}

func initLogger() *slog.Logger {
	handler := slog.NewTextHandler(os.Stdout, nil)
	logger := slog.New(handler)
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
	err = declareQueue(br)
	if err != nil {
		return nil, labelerrors.NewLabelError(labelApp+".InitBroker", fmt.Errorf("error declare queue: %w", err))
	}
	return br, nil
}
func declareQueue(br *broker.Broker) error {
	for _, name := range []string{broker.AvatarsExchangeName + ".thumbnails", broker.AvatarsExchangeName + ".deletions"} {
		if err := br.DeclareQueue(name); err != nil {
			return err
		}
	}
	return nil
}
func (d *appDeps) initServer() (*http.Server, error) {
	avatarService := d.initAvatarService()
	router, err := route.New(
		route.WithAPIV1(v1.NewHandler(avatarService)),
		route.WithWeb(web.NewHandler(avatarService)),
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
	return service.NewAvatarService(service.AvatarProp{
		Repository: repo,
		S3:         d.s3,
		Broker:     d.broker,
		Log:        d.log,
	})
}
func (d *appDeps) initAvatarRepository() *repository.AvatarRepository {
	return repository.NewAvatarRepository(d.db)
}
