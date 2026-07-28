package avatars

import (
	"context"
	"io"
	"log/slog"

	"gophprofile/internal/domain"
)

var testLog = slog.New(slog.NewTextHandler(io.Discard, nil))

type mockService struct {
	uploadFn   func(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error)
	getFn      func(ctx context.Context, id string) (*domain.Avatar, error)
	imageFn    func(ctx context.Context, id, size string) ([]byte, string, error)
	deleteFn   func(ctx context.Context, id string) error
	metadataFn func(ctx context.Context, id string) (*domain.Avatar, error)
}

func (m *mockService) Upload(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
	return m.uploadFn(ctx, userID, fileName, mimeType, size, body)
}

func (m *mockService) Get(ctx context.Context, id string) (*domain.Avatar, error) {
	return m.getFn(ctx, id)
}

func (m *mockService) Image(ctx context.Context, id, size string) ([]byte, string, error) {
	return m.imageFn(ctx, id, size)
}

func (m *mockService) Delete(ctx context.Context, id string) error {
	return m.deleteFn(ctx, id)
}

func (m *mockService) Metadata(ctx context.Context, id string) (*domain.Avatar, error) {
	return m.metadataFn(ctx, id)
}
