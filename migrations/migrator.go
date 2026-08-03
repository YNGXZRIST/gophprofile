// Package migrations embeds the PostgreSQL schema migrations and applies them
// to a database at startup.
package migrations

import (
	"database/sql"
	"embed"
	"fmt"
	"gophprofile/internal/shared/migrator"

	"github.com/golang-migrate/migrate/v4/database/postgres"
)

//go:embed *sql

// FS holds migration SQL files embedded in the binary.
var FS embed.FS

// Driver names used to reach PostgreSQL: PGX is the database/sql driver the
// connection is opened with, Postgres is the golang-migrate database name the
// migration runner is told to use.
const (
	PGX      = "pgx"
	Postgres = "postgres"
)

// Migrate opens a connection with dsn and runs migrate.Up(); an empty dsn is an error.
func Migrate(dsn string) error {
	if dsn == "" {
		return fmt.Errorf("database DSN is not set")
	}

	db, err := sql.Open(PGX, dsn)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer db.Close()

	dbDriver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("postgres driver: %w", err)
	}
	defer dbDriver.Close()

	return migrator.Run(FS, dbDriver, Postgres)
}
