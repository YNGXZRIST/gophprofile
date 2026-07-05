package service

import (
	"context"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/repository"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/s3"
	"io"
	"log/slog"
)

type AvatarService struct {
	repository *repository.AvatarRepository
	s3         *s3.Client
	broker     *broker.Broker
	log        *slog.Logger
}
type AvatarProp struct {
	Repository *repository.AvatarRepository
	S3         *s3.Client
	Broker     *broker.Broker
	Log        *slog.Logger
}

func NewAvatarService(prop AvatarProp) *AvatarService {
	return &AvatarService{
		repository: prop.Repository,
		s3:         prop.S3,
		broker:     prop.Broker,
		log:        prop.Log,
	}
}

// Upload persists a new avatar record for the user.
func (s *AvatarService) Upload(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
	avatar := &domain.Avatar{
		UserID:           userID,
		FileName:         fileName,
		MimeType:         mimeType,
		SizeBytes:        size,
		UploadStatus:     domain.StatusUploading,
		ProcessingStatus: domain.StatusPending,
	}
	if err := s.repository.Add(ctx, avatar); err != nil {
		return nil, err
	}
	return avatar, nil
}

// Get returns a single avatar by its id.
func (s *AvatarService) Get(ctx context.Context, id string) (*domain.Avatar, error) {
	return s.repository.Get(ctx, id)
}

// Metadata returns the metadata of a single avatar by its id.
func (s *AvatarService) Metadata(ctx context.Context, id string) (*domain.Avatar, error) {
	return s.repository.Get(ctx, id)
}

// Delete removes a single avatar by its id.
func (s *AvatarService) Delete(ctx context.Context, id string) error {
	return s.repository.Delete(ctx, id)
}

// GetUserAvatar returns the current avatar of the user.
func (s *AvatarService) GetUserAvatar(ctx context.Context, userID string) (*domain.Avatar, error) {
	return s.repository.GetByUser(ctx, userID)
}

// ListUserAvatars returns all avatars of the user.
func (s *AvatarService) ListUserAvatars(ctx context.Context, userID string) ([]domain.Avatar, error) {
	return s.repository.ListByUser(ctx, userID)
}

// DeleteUserAvatar removes the current avatar of the user.
func (s *AvatarService) DeleteUserAvatar(ctx context.Context, userID string) error {
	avatar, err := s.repository.GetByUser(ctx, userID)
	if err != nil {
		return err
	}
	return s.repository.Delete(ctx, avatar.ID)
}
