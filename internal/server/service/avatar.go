package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"gophprofile/internal/domain"
	"gophprofile/internal/server/repository"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/errors/labelerrors"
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

// allowedMimeTypes is the set of MIME types accepted for avatar uploads.
var allowedMimeTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// Upload stores the original file in S3 and persists a new avatar record for the user.
func (s *AvatarService) Upload(ctx context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
	if size > domain.MaxAvatarSize {
		return nil, domain.ErrFileTooLarge
	}
	if !allowedMimeTypes[mimeType] {
		return nil, domain.ErrInvalidContentType
	}
	objectKey, err := newObjectKey(userID, fileName)
	if err != nil {
		return nil, labelerrors.NewLabelError("Avatar.Upload.Key", err)
	}
	avatar := &domain.Avatar{
		UserID:           userID,
		FileName:         fileName,
		MimeType:         mimeType,
		SizeBytes:        size,
		KeyS3:            objectKey,
		UploadStatus:     domain.StatusUploading,
		ProcessingStatus: domain.StatusPending,
	}
	if err = s.s3.Upload(ctx, s3.AvatarsBucket, objectKey, body); err != nil {
		return nil, labelerrors.NewLabelError("Avatar.Upload", err)
	}
	if err = s.repository.Add(ctx, avatar); err != nil {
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
	avatar, err := s.repository.Get(ctx, id)
	if err != nil {
		return err
	}
	if avatar.KeyS3 != "" {
		if err = s.s3.Delete(ctx, s3.AvatarsBucket, avatar.KeyS3); err != nil {
			return err
		}
	}
	for _, key := range avatar.ThumbnailKeys {
		if err = s.s3.Delete(ctx, s3.AvatarsBucket, key); err != nil {
			return err
		}
	}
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
	return s.Delete(ctx, avatar.ID)
}

// newObjectKey builds a unique S3 object key scoped to the user.
func newObjectKey(userID, fileName string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s/%s", userID, hex.EncodeToString(buf), fileName), nil
}
