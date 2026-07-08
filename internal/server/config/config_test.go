package config

import (
	"os"
	"testing"
)

func unsetAll(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		t.Setenv(k, "sentinel")
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unset %s: %v", k, err)
		}
	}
}

func TestLoadDefaults(t *testing.T) {
	unsetAll(t,
		"SERVER_ADDR", "DATABASE_DSN", "RABBITMQ_URL",
		"S3_ENDPOINT", "S3_ACCESS_KEY", "S3_SECRET_KEY",
		"S3_BUCKET", "S3_REGION", "S3_USE_SSL",
	)

	got := Load()

	if got.ServerAddr != ":8080" {
		t.Errorf("ServerAddr = %q, want %q", got.ServerAddr, ":8080")
	}
	if got.DatabaseDSN != "postgres://avatars:avatars@localhost:5432/avatars?sslmode=disable" {
		t.Errorf("DatabaseDSN = %q", got.DatabaseDSN)
	}
	if got.RabbitMQURL != "amqp://guest:guest@localhost:5672/" {
		t.Errorf("RabbitMQURL = %q", got.RabbitMQURL)
	}
	if got.S3.Endpoint != "localhost:9000" {
		t.Errorf("S3.Endpoint = %q", got.S3.Endpoint)
	}
	if got.S3.AccessKey != "minioadmin" {
		t.Errorf("S3.AccessKey = %q", got.S3.AccessKey)
	}
	if got.S3.SecretKey != "minioadmin" {
		t.Errorf("S3.SecretKey = %q", got.S3.SecretKey)
	}
	if got.S3.Bucket != "avatars" {
		t.Errorf("S3.Bucket = %q", got.S3.Bucket)
	}
	if got.S3.Region != "us-east-1" {
		t.Errorf("S3.Region = %q", got.S3.Region)
	}
	if got.S3.UseSSL != false {
		t.Errorf("S3.UseSSL = %v, want false", got.S3.UseSSL)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("SERVER_ADDR", ":9999")
	t.Setenv("DATABASE_DSN", "postgres://u:p@db:5432/x")
	t.Setenv("RABBITMQ_URL", "amqp://u:p@mq:5672/")
	t.Setenv("S3_ENDPOINT", "s3:1234")
	t.Setenv("S3_ACCESS_KEY", "ak")
	t.Setenv("S3_SECRET_KEY", "sk")
	t.Setenv("S3_BUCKET", "mybucket")
	t.Setenv("S3_REGION", "eu-west-1")
	t.Setenv("S3_USE_SSL", "true")

	got := Load()

	if got.ServerAddr != ":9999" {
		t.Errorf("ServerAddr = %q", got.ServerAddr)
	}
	if got.DatabaseDSN != "postgres://u:p@db:5432/x" {
		t.Errorf("DatabaseDSN = %q", got.DatabaseDSN)
	}
	if got.RabbitMQURL != "amqp://u:p@mq:5672/" {
		t.Errorf("RabbitMQURL = %q", got.RabbitMQURL)
	}
	if got.S3.Endpoint != "s3:1234" {
		t.Errorf("S3.Endpoint = %q", got.S3.Endpoint)
	}
	if got.S3.AccessKey != "ak" {
		t.Errorf("S3.AccessKey = %q", got.S3.AccessKey)
	}
	if got.S3.SecretKey != "sk" {
		t.Errorf("S3.SecretKey = %q", got.S3.SecretKey)
	}
	if got.S3.Bucket != "mybucket" {
		t.Errorf("S3.Bucket = %q", got.S3.Bucket)
	}
	if got.S3.Region != "eu-west-1" {
		t.Errorf("S3.Region = %q", got.S3.Region)
	}
	if got.S3.UseSSL != true {
		t.Errorf("S3.UseSSL = %v, want true", got.S3.UseSSL)
	}
}
