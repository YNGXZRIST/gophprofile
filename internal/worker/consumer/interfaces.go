package consumer

import (
	"context"
	"gophprofile/internal/domain"
	"io"

	amqp "github.com/rabbitmq/amqp091-go"
)

type avatarRepo interface {
	SetProcessed(ctx context.Context, id string, width, height int, thumbnails domain.ThumbnailKeys) error
	SetStatus(ctx context.Context, id, status string) error
}

type storage interface {
	Download(ctx context.Context, bucket, key string) ([]byte, error)
	Upload(ctx context.Context, bucket, key string, r io.ReadSeeker) error
	Delete(ctx context.Context, bucket, key string) error
}

type messageBroker interface {
	Consume(queue string) (<-chan amqp.Delivery, error)
}
