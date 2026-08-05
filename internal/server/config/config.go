// Package config collects the runtime settings of the avatar server from the
// process environment and exposes them as a single value, applying local
// development defaults whenever a variable is unset.
package config

import (
	"gophprofile/internal/shared/env"
	"gophprofile/internal/shared/s3"
)

// Flags holds the runtime settings of the server: the addresses the HTTP server
// and the Prometheus metrics endpoint listen on, the PostgreSQL connection
// string, the RabbitMQ URL and the S3 storage credentials.
type Flags struct {
	ServerAddr  string
	MetricsAddr string
	DatabaseDSN string
	RabbitMQURL string
	S3          s3.Config
}

// Load reads the configuration from the environment and never fails: any
// variable that is unset or empty falls back to a value suited to a local
// development stack (port 8080, PostgreSQL, RabbitMQ and MinIO on localhost).
// It always returns a non-nil value and performs no validation of the settings.
func Load() *Flags {
	return &Flags{
		ServerAddr:  env.Get(env.ServerAddr, ":8080"),
		MetricsAddr: env.Get(env.MetricsAddr, env.DefaultMetricsAddr),
		DatabaseDSN: env.Get(env.DatabaseDSN, "postgres://avatars:avatars@localhost:5432/avatars?sslmode=disable"),
		RabbitMQURL: env.Get(env.RabbitMQURL, "amqp://guest:guest@localhost:5672/"),
		S3: s3.Config{
			Endpoint:  env.Get(env.S3Endpoint, "localhost:9000"),
			AccessKey: env.Get(env.S3AccessKey, "minioadmin"),
			SecretKey: env.Get(env.S3SecretKey, "minioadmin"),
			Bucket:    env.Get(env.S3Bucket, "avatars"),
			Region:    env.Get(env.S3Region, "us-east-1"),
			UseSSL:    env.GetBool(env.S3UseSSL, false),
		},
	}
}
