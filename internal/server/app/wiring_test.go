package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"gophprofile/internal/server/config"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/s3"
)

var testLog = slog.New(slog.NewTextHandler(io.Discard, nil))

func lazyDB(t *testing.T) *conn.DB {
	t.Helper()
	db, err := conn.NewConn(conn.NewCfg("postgres://u:p@localhost:5432/db?sslmode=disable"))
	if err != nil {
		t.Fatalf("NewConn: %v", err)
	}
	return db
}

func fullDeps(t *testing.T) *appDeps {
	t.Helper()
	return &appDeps{
		cfg: &config.Flags{ServerAddr: ":0"},
		log: testLog,
		db:  lazyDB(t),
		s3:  s3.NewClient(s3.Config{Region: "us-east-1"}),
	}
}

func TestCheckAndSetLogger_Init(t *testing.T) {
	d := &appDeps{}
	d.checkAndSetLogger()
	if d.log == nil {
		t.Fatal("expected logger to be set")
	}
}

func TestCheckAndSetLogger_EarlyReturn(t *testing.T) {
	d := &appDeps{log: testLog}
	d.checkAndSetLogger()
	if d.log != testLog {
		t.Fatal("expected preset logger to remain")
	}
}

func TestCheckAndSetS3(t *testing.T) {
	d := &appDeps{cfg: &config.Flags{}}
	d.checkAndSetS3()
	if d.s3 == nil {
		t.Fatal("expected s3 to be set")
	}
	prev := d.s3
	d.checkAndSetS3()
	if d.s3 != prev {
		t.Fatal("expected preset s3 to remain")
	}
}

func TestCheckAndSetDB(t *testing.T) {
	d := &appDeps{cfg: &config.Flags{DatabaseDSN: "postgres://u:p@localhost:5432/db?sslmode=disable"}}
	if err := d.checkAndSetDB(); err != nil {
		t.Fatalf("checkAndSetDB: %v", err)
	}
	if d.db == nil {
		t.Fatal("expected db to be set")
	}
	if err := d.checkAndSetDB(); err != nil {
		t.Fatalf("checkAndSetDB (preset): %v", err)
	}
}

func TestCheckAndSetDB_Error(t *testing.T) {
	d := &appDeps{cfg: &config.Flags{DatabaseDSN: ""}}
	if err := d.checkAndSetDB(); err == nil {
		t.Fatal("expected error for empty DSN")
	}
}

func TestCheckAndSetBroker_EarlyReturn(t *testing.T) {
	d := &appDeps{broker: &broker.Broker{}}
	if err := d.checkAndSetBroker(); err != nil {
		t.Fatalf("checkAndSetBroker (preset): %v", err)
	}
}

func TestCheckAndSetBroker_Error(t *testing.T) {
	d := &appDeps{cfg: &config.Flags{RabbitMQURL: "amqp://guest:guest@127.0.0.1:1/"}}
	if err := d.checkAndSetBroker(); err == nil {
		t.Fatal("expected broker connection error")
	}
}

func TestInitServer(t *testing.T) {
	d := fullDeps(t)
	srv, err := d.initServer()
	if err != nil {
		t.Fatalf("initServer: %v", err)
	}
	if srv == nil {
		t.Fatal("expected non-nil server")
	}
}

func TestMigrate_Error(t *testing.T) {
	d := &appDeps{cfg: &config.Flags{DatabaseDSN: ""}}
	if err := d.migrate(); err == nil {
		t.Fatal("expected migrate error for empty DSN")
	}
}

func TestStart_Error(t *testing.T) {
	a := &App{server: &http.Server{Addr: "invalid-address"}}
	if err := a.Start(); err == nil {
		t.Fatal("expected ListenAndServe error")
	}
}

func TestShutdown_Aggregates(t *testing.T) {
	failFn := func(context.Context) error { return errors.New("boom") }
	a := &App{
		deps: &appDeps{
			shutdownTracer:  failFn,
			shutdownLogger:  func(context.Context) error { return nil },
			shutdownMetrics: failFn,
		},
		server: &http.Server{},
	}

	if err := a.Shutdown(context.Background()); err == nil {
		t.Fatal("expected aggregated shutdown error")
	}
}

func TestShutdown_DBClose(t *testing.T) {
	a := &App{
		deps:   &appDeps{db: lazyDB(t)},
		server: &http.Server{},
	}
	if err := a.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
}

func TestWithShutdownOptions(t *testing.T) {
	fn := func(context.Context) error { return nil }
	for _, opt := range []Option{WithTracerShutdown(fn), WithLoggerShutdown(fn), WithMetricsShutdown(fn)} {
		d := &appDeps{}
		if err := opt(d); err != nil {
			t.Fatalf("option error: %v", err)
		}
	}
	for _, opt := range []Option{WithTracerShutdown(nil), WithLoggerShutdown(nil), WithMetricsShutdown(nil)} {
		d := &appDeps{}
		if err := opt(d); err == nil {
			t.Fatal("expected error for nil shutdown func")
		}
	}
}

func TestBootstrap_BrokerError(t *testing.T) {
	t.Setenv("DATABASE_DSN", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("RABBITMQ_URL", "amqp://guest:guest@127.0.0.1:1/")

	if _, err := Bootstrap(WithConfig(), WithLogger(testLog)); err == nil {
		t.Fatal("expected broker error during bootstrap")
	}
}

func TestBootstrap_MissingConfig(t *testing.T) {
	if _, err := Bootstrap(WithLogger(testLog)); err == nil {
		t.Fatal("expected error when config is missing")
	}
}

func TestBootstrap_OptionError(t *testing.T) {
	if _, err := Bootstrap(WithDB(nil)); err == nil {
		t.Fatal("expected option error")
	}
}
