// Package config reads the worker runtime settings — database, RabbitMQ and
// S3 connection parameters — from environment variables.
package config

import (
	"gophprofile/internal/shared/env"
	"gophprofile/internal/shared/s3"
)

// Flags holds the worker configuration: the PostgreSQL DSN, the RabbitMQ
// connection URL and the S3 object storage settings.
type Flags struct {
	DatabaseDSN string
	RabbitMQURL string
	S3          s3.Config
}

// Load reads the configuration from the environment, substituting local
// development defaults for every variable that is unset or empty. It never
// fails and always returns a usable Flags value.
func Load() *Flags {
	return &Flags{
		DatabaseDSN: env.Get("DATABASE_DSN", "postgres://avatars:avatars@localhost:5432/avatars?sslmode=disable"),
		RabbitMQURL: env.Get("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		S3: s3.Config{
			Endpoint:  env.Get("S3_ENDPOINT", "localhost:9000"),
			AccessKey: env.Get("S3_ACCESS_KEY", "minioadmin"),
			SecretKey: env.Get("S3_SECRET_KEY", "minioadmin"),
			Bucket:    env.Get("S3_BUCKET", "avatars"),
			Region:    env.Get("S3_REGION", "us-east-1"),
			UseSSL:    env.GetBool("S3_USE_SSL", false),
		},
	}
}
