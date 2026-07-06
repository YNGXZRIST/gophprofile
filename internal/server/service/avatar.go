package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"gophprofile/internal/domain"
	"gophprofile/internal/repository"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/db/trmanager"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/s3"
	"io"
	"log/slog"
)

type AvatarService struct {
	repository *repository.AvatarRepository
	outbox     *repository.OutboxRepository
	s3         *s3.Client
	broker     *broker.Broker
	log        *slog.Logger
	txManager  *trmanager.Manager
}
type AvatarProp struct {
	Repository *repository.AvatarRepository
	Outbox     *repository.OutboxRepository
	S3         *s3.Client
	Broker     *broker.Broker
	Log        *slog.Logger
	TxManager  *trmanager.Manager
}

func NewAvatarService(prop AvatarProp) *AvatarService {
	return &AvatarService{
		repository: prop.Repository,
		s3:         prop.S3,
		broker:     prop.Broker,
		log:        prop.Log,
		txManager:  prop.TxManager,
		outbox:     prop.Outbox,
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
	err := validateAvatar(mimeType, size)

	if err != nil {
		return nil, err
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

	err = s.txManager.WithinTx(ctx, nil, func(ctx context.Context) error {

		if err = s.repository.Add(ctx, avatar); err != nil {
			return err
		}

		return s.outbox.Add(ctx, broker.AvatarsThumbnailsQueueName, &broker.AvatarUploadEvent{
			AvatarID: avatar.ID,
			UserID:   avatar.UserID,
			S3Key:    avatar.KeyS3,
		})
	})

	if err != nil {
		return nil, labelerrors.NewLabelError("Avatar.Upload.Tx", err)
	}
	return avatar, nil
}
func validateAvatar(mimeType string, size int64) error {
	if size > domain.MaxAvatarSize {
		return domain.ErrFileTooLarge
	}
	if !allowedMimeTypes[mimeType] {
		return domain.ErrInvalidContentType
	}
	return nil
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

	s3keys := make([]string, 0, len(avatar.ThumbnailKeys)+1)
	if avatar.KeyS3 != "" {
		s3keys = append(s3keys, avatar.KeyS3)
	}
	for _, v := range avatar.ThumbnailKeys {
		s3keys = append(s3keys, v)
	}

	err = s.txManager.WithinTx(ctx, nil, func(ctx context.Context) error {
		if err = s.repository.Delete(ctx, id); err != nil {
			return err
		}
		return s.outbox.Add(ctx, broker.AvatarsDeletionsQueueName, &broker.AvatarDeleteEvent{
			AvatarID: avatar.ID,
			S3Keys:   s3keys,
		})
	})
	if err != nil {
		return labelerrors.NewLabelError("Avatar.Delete.Tx", err)
	}
	return nil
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
