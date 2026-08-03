// Package conn provides SQL connection wrapper with retry helpers.
package conn

import (
	"context"
	"database/sql"
	"fmt"
	"gophprofile/internal/shared/db/retryable"
	"gophprofile/internal/shared/errors/labelerrors"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// Labels prefixed onto errors returned by this package so the failing layer and
// call site can be identified from the error message.
const (
	// DBLabel is base label for DB-related errors.
	DBLabel = "DB"
	// PGXLabel is label prefix for pgx connection operations.
	PGXLabel = DBLabel + ".PGX"
)

// DB wraps sql.DB and DB configuration.
type DB struct {
	*sql.DB
	*Config
}

var tracer = otel.Tracer("gophprofile/internal/shared/db/conn")

// NewConn opens new PostgreSQL connection.
func NewConn(cfg *Config) (*DB, error) {
	if cfg == nil || cfg.DSN == "" {
		return nil, labelerrors.NewLabelError(PGXLabel+".NewConn.DSN", fmt.Errorf("database DSN is not set"))
	}
	connCfg, err := pgx.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, labelerrors.NewLabelError(PGXLabel+".ParseConfig", fmt.Errorf("failed to parse DSN: %w", err))
	}
	connCfg.Tracer = otelpgx.NewTracer()
	conn, err := sql.Open("pgx", stdlib.RegisterConnConfig(connCfg))
	if err != nil {
		return nil, labelerrors.NewLabelError(PGXLabel+".NewConn.Open", fmt.Errorf("error connecting to database: %w", err))
	}
	return &DB{DB: conn, Config: cfg}, nil
}

// ExecContext executes SQL statement with retries.
func (d *DB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	ctx, span := tracer.Start(ctx, "db.execContext")
	defer span.End()
	attempts := 0
	res, err := retryable.RunWithRetry(ctx, func() (sql.Result, error) {
		attempts++
		return d.DB.ExecContext(ctx, query, args...)
	})
	span.SetAttributes(attribute.Int("db.retry.attempts", attempts))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "exec failed")
	}
	return res, err
}

// QueryContext runs SQL query with retries.
func (d *DB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	ctx, span := tracer.Start(ctx, "db.queryContext")
	defer span.End()
	attempts := 0
	res, err := retryable.RunWithRetry(ctx, func() (*sql.Rows, error) {
		attempts++
		return d.DB.QueryContext(ctx, query, args...)
	})
	span.SetAttributes(attribute.Int("db.retry.attempts", attempts))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "query failed")
	}
	return res, err

}
