package service

import (
	"context"
	"database/sql"
	"gophprofile/internal/domain"
	"io"
)

type mockAvatarRepository struct {
	AddFunc        func(ctx context.Context, avatar *domain.Avatar) error
	GetFunc        func(ctx context.Context, id string) (*domain.Avatar, error)
	DeleteFunc     func(ctx context.Context, id string) error
	GetByUserFunc  func(ctx context.Context, userID string) (*domain.Avatar, error)
	ListByUserFunc func(ctx context.Context, userID string) ([]domain.Avatar, error)

	AddCalls        []*domain.Avatar
	GetCalls        []string
	DeleteCalls     []string
	GetByUserCalls  []string
	ListByUserCalls []string
}

func (m *mockAvatarRepository) Add(ctx context.Context, avatar *domain.Avatar) error {
	m.AddCalls = append(m.AddCalls, avatar)
	if m.AddFunc != nil {
		return m.AddFunc(ctx, avatar)
	}
	return nil
}

func (m *mockAvatarRepository) Get(ctx context.Context, id string) (*domain.Avatar, error) {
	m.GetCalls = append(m.GetCalls, id)
	if m.GetFunc != nil {
		return m.GetFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockAvatarRepository) Delete(ctx context.Context, id string) error {
	m.DeleteCalls = append(m.DeleteCalls, id)
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *mockAvatarRepository) GetByUser(ctx context.Context, userID string) (*domain.Avatar, error) {
	m.GetByUserCalls = append(m.GetByUserCalls, userID)
	if m.GetByUserFunc != nil {
		return m.GetByUserFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockAvatarRepository) ListByUser(ctx context.Context, userID string) ([]domain.Avatar, error) {
	m.ListByUserCalls = append(m.ListByUserCalls, userID)
	if m.ListByUserFunc != nil {
		return m.ListByUserFunc(ctx, userID)
	}
	return nil, nil
}

type outboxCall struct {
	Queue   string
	Payload any
}

type mockOutboxRepository struct {
	AddFunc func(ctx context.Context, queue string, payload any) error

	AddCalls []outboxCall
}

func (m *mockOutboxRepository) Add(ctx context.Context, queue string, payload any) error {
	m.AddCalls = append(m.AddCalls, outboxCall{Queue: queue, Payload: payload})
	if m.AddFunc != nil {
		return m.AddFunc(ctx, queue, payload)
	}
	return nil
}

type uploadCall struct {
	Bucket string
	Key    string
}

type mockStorage struct {
	UploadFunc   func(ctx context.Context, bucket, key string, r io.ReadSeeker) error
	DownloadFunc func(ctx context.Context, bucket, key string) ([]byte, error)
	DeleteFunc   func(ctx context.Context, bucket, key string) error

	UploadCalls []uploadCall
}

func (m *mockStorage) Upload(ctx context.Context, bucket, key string, r io.ReadSeeker) error {
	m.UploadCalls = append(m.UploadCalls, uploadCall{Bucket: bucket, Key: key})
	if m.UploadFunc != nil {
		return m.UploadFunc(ctx, bucket, key, r)
	}
	return nil
}

func (m *mockStorage) Download(ctx context.Context, bucket, key string) ([]byte, error) {
	if m.DownloadFunc != nil {
		return m.DownloadFunc(ctx, bucket, key)
	}
	return nil, nil
}

func (m *mockStorage) Delete(ctx context.Context, bucket, key string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, bucket, key)
	}
	return nil
}

type mockTxManager struct {
	WithinTxFunc func(ctx context.Context, opts *sql.TxOptions, fn func(ctx context.Context) error) error

	WithinTxCalls int
}

func (m *mockTxManager) WithinTx(ctx context.Context, opts *sql.TxOptions, fn func(ctx context.Context) error) error {
	m.WithinTxCalls++
	if m.WithinTxFunc != nil {
		return m.WithinTxFunc(ctx, opts, fn)
	}
	return fn(ctx)
}

func failingTx(err error) func(ctx context.Context, opts *sql.TxOptions, fn func(ctx context.Context) error) error {
	return func(ctx context.Context, opts *sql.TxOptions, fn func(ctx context.Context) error) error {
		return err
	}
}
