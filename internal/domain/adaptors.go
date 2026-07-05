package domain

import (
	"context"
	"io"
)

type AvatarRepository interface {
	Add(ctx context.Context, a *Avatar) error
	Get(ctx context.Context, id string) (*Avatar, error)
	Delete(ctx context.Context, id string) error
	GetByUser(ctx context.Context, userID string) (*Avatar, error)
	ListByUser(ctx context.Context, userID string) ([]Avatar, error)
}
type Storage interface {
	Put(ctx context.Context, key string, r io.ReadSeeker, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}
type Publisher interface {
	PublishThumbnail(ctx context.Context, avatarID string) error
}
