package config

import (
	"gophprofile/internal/shared/s3"
	"os"
	"strconv"
)

type Flags struct {
	ServerAddr  string
	DatabaseDSN string
	RabbitMQURL string
	S3          s3.Config
}

func Load() *Flags {
	return &Flags{
		ServerAddr:  getEnv("SERVER_ADDR", ":8080"),
		DatabaseDSN: getEnv("DATABASE_DSN", "postgres://avatars:avatars@localhost:5432/avatars?sslmode=disable"),
		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		S3: s3.Config{
			Endpoint:  getEnv("S3_ENDPOINT", "localhost:9000"),
			AccessKey: getEnv("S3_ACCESS_KEY", "minioadmin"),
			SecretKey: getEnv("S3_SECRET_KEY", "minioadmin"),
			Bucket:    getEnv("S3_BUCKET", "avatars"),
			Region:    getEnv("S3_REGION", "us-east-1"),
			UseSSL:    getEnvBool("S3_USE_SSL", false),
		},
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
