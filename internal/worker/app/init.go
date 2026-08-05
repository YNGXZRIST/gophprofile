package app

import (
	"context"
	"fmt"
	"gophprofile/internal/repository"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/logger"
	"gophprofile/internal/shared/metrics"
	"gophprofile/internal/shared/s3"
	"gophprofile/internal/worker/config"
	"gophprofile/internal/worker/consumer"
	"gophprofile/internal/worker/publisher"
	"log/slog"
	"net/http"
	"os"
	"time"
)

const publishInterval = 5 * time.Second

type appDeps struct {
	cfg             *config.Flags
	log             *slog.Logger
	db              *conn.DB
	s3              *s3.Client
	broker          *broker.Broker
	outbox          *repository.OutboxRepository
	avatar          *repository.AvatarRepository
	metricsServer   *http.Server
	shutdownTracer  func(context.Context) error
	shutdownLogger  func(context.Context) error
	shutdownMetrics func(context.Context) error
}
type workerRepos struct {
	outbox *repository.OutboxRepository
	avatar *repository.AvatarRepository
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

func initLogger() *slog.Logger {
	return slog.New(&logger.TraceHandler{Handler: slog.NewJSONHandler(os.Stdout, nil)})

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
	return s3.NewClient(cfg)
}
func initBroker(url string) (*broker.Broker, error) {
	br, err := broker.NewBroker(url)
	if err != nil {
		return nil, labelerrors.NewLabelError(labelApp+".InitBroker", fmt.Errorf("error creating broker: %w", err))
	}
	return br, nil
}
func (d *appDeps) initPublisher() *publisher.Publisher {
	return publisher.NewPublisher(publisher.Props{
		Interval: publishInterval,
		Outbox:   d.outbox,
		Broker:   d.broker,
	})
}
func (d *appDeps) initConsumer() *consumer.Consumer {
	return consumer.NewConsumer(consumer.Props{
		Avatar: d.avatar,
		Broker: d.broker,
		S3:     d.s3,
		Log:    d.log,
	})
}

func (d *appDeps) checkAndSetMetricsServer() {
	if d.metricsServer != nil {
		return
	}
	d.metricsServer = metrics.NewServer(d.cfg.MetricsAddr)
}

func (d *appDeps) initRepos() {
	d.outbox = repository.NewOutboxRepository(d.db)
	d.avatar = repository.NewAvatarRepository(d.db)
}

func (d *appDeps) declareQueues() error {
	for _, name := range []string{
		broker.AvatarsThumbnailsQueueName,
		broker.AvatarsDeletionsQueueName,
	} {
		if err := d.broker.DeclareQueue(name); err != nil {
			return labelerrors.NewLabelError(labelApp+".DeclareQueues", err)
		}
	}
	return nil
}
