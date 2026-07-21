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
		ServerAddr:  env.Get(env.ServerAddr, ":8080"),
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
