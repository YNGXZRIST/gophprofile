// Package env provides helpers for reading configuration from environment
// variables, together with the canonical names of every variable the services
// read and the defaults used when a variable is not set.
package env

import (
	"os"
	"strconv"
)

// Default OpenTelemetry service names, used when OTEL_SERVICE_NAME is not set.
const (
	ServiceNameWorker = "goph-profile-worker"
	ServiceNameServer = "goph-profile-server"
)

// Version is the application version reported as an OpenTelemetry resource attribute.
const Version = "1.0.0"

// DefaultMetricsAddr is the address the Prometheus scrape endpoint listens on
// when METRICS_ADDR is not set.
const DefaultMetricsAddr = ":9100"

// Names of the environment variables read by the server and the worker.
const (
	OtelServiceName = "OTEL_SERVICE_NAME"
	DatabaseDSN     = "DATABASE_DSN"
	ServerAddr      = "SERVER_ADDR"
	MetricsAddr     = "METRICS_ADDR"
	RabbitMQURL     = "RABBITMQ_URL"
	S3Endpoint      = "S3_ENDPOINT"
	S3AccessKey     = "S3_ACCESS_KEY"
	S3SecretKey     = "S3_SECRET_KEY"
	S3Bucket        = "S3_BUCKET"
	S3Region        = "S3_REGION"
	S3UseSSL        = "S3_USE_SSL"
)

// Get returns the value of the environment variable or fallback if unset or empty.
func Get(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// GetBool parses the environment variable as a bool or returns fallback.
func GetBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
