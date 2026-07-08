package config

import (
	"gophprofile/internal/shared/env"
	"gophprofile/internal/shared/s3"
)

type Flags struct {
	ServerAddr  string
	DatabaseDSN string
	RabbitMQURL string
	S3          s3.Config
}

func Load() *Flags {
	return &Flags{
		ServerAddr:  env.Get("SERVER_ADDR", ":8080"),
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
