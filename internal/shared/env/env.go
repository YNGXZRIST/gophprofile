package env

import (
	"os"
	"strconv"
)

const (
	ServiceNameWorker = "goph-profile-worker"
	ServiceNameServer = "goph-profile-server"
)
const Version = "1.0.0"

const (
	OtelServiceName = "OTEL_SERVICE_NAME"
	DatabaseDSN     = "DATABASE_DSN"
	ServerAddr      = "SERVER_ADDR"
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
