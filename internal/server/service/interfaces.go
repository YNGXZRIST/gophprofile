package service

import (
	"context"
	"database/sql"
	"gophprofile/internal/domain"
	"io"
)

type avatarRepository interface {
	Add(ctx context.Context, avatar *domain.Avatar) error
	Get(ctx context.Context, id string) (*domain.Avatar, error)
	Delete(ctx context.Context, id string) error
	GetByUser(ctx context.Context, userID string) (*domain.Avatar, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Avatar, error)
}

type outboxRepository interface {
	Add(ctx context.Context, queue string, payload any) error
}

type storage interface {
	Upload(ctx context.Context, bucket, key string, r io.ReadSeeker) error
	Download(ctx context.Context, bucket, key string) ([]byte, error)
	Delete(ctx context.Context, bucket, key string) error
}

type txManager interface {
	WithinTx(ctx context.Context, opts *sql.TxOptions, fn func(ctx context.Context) error) error
}
