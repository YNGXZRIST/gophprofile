// Package service holds the business logic of the avatar server: it validates
// and stores uploaded images in S3, keeps their metadata in the database,
// publishes thumbnail and deletion events through the transactional outbox, and
// reports the health of the underlying infrastructure.
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"gophprofile/internal/domain"
	m "gophprofile/internal/server/metrics"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/errors/labelerrors"
	"gophprofile/internal/shared/logger"
	"gophprofile/internal/shared/s3"
	"io"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

const (
	success = "success"
	failure = "failure"
)

// AvatarService implements the avatar use cases on top of the metadata
// repository, the S3 storage and the transactional outbox. Metadata changes and
// the events announcing them are committed in a single transaction, so the
// background workers never see an event without the matching record.
type AvatarService struct {
	repository avatarRepository
	outbox     outboxRepository
	s3         storage
	log        *slog.Logger
	txManager  txManager
}

// AvatarProp carries the collaborators required to build an AvatarService.
// All of them are mandatory: the service dereferences each one during normal
// operation.
type AvatarProp struct {
	Repository avatarRepository
	Outbox     outboxRepository
	S3         storage
	Log        *slog.Logger
	TxManager  txManager
}

// NewAvatarService returns an AvatarService wired with the given collaborators.
// It only stores them, so it never fails and opens no connection; missing
// collaborators surface later as a panic when the corresponding use case runs.
func NewAvatarService(prop AvatarProp) *AvatarService {
	return &AvatarService{
		repository: prop.Repository,
		s3:         prop.S3,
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
var tracer = otel.Tracer("gophprofile/internal/server/service")

// Upload stores the original file in S3 and persists a new avatar record for the user.
func (s *AvatarService) Upload(ctxP context.Context, userID, fileName, mimeType string, size int64, body io.ReadSeeker) (*domain.Avatar, error) {
	ctx, span := tracer.Start(ctxP, "AvatarService.Upload")
	defer span.End()
	err := validateAvatar(mimeType, size)
	if err != nil {
		return nil, err
	}

	objectKey, err := newObjectKey(userID, fileName)

	if err != nil {
		return nil, labelerrors.NewLabelError("AvatarService.Upload.Key", err)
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
	timer := time.Now()

	if err = s.s3.Upload(ctx, s3.AvatarsBucket, objectKey, body); err != nil {
		m.UploadDuration.Record(ctx, time.Since(timer).Seconds(),
			metric.WithAttributes(
				attribute.String("status", failure),
			))
		span.RecordError(labelerrors.NewLabelError("AvatarService.Upload.S3", err))
		span.SetStatus(codes.Error, "s3 upload failed")
		return nil, labelerrors.NewLabelError("AvatarService.Upload", err)
	}
	m.UploadDuration.Record(ctx, time.Since(timer).Seconds(),
		metric.WithAttributes(
			attribute.String("status", success),
		))
	m.TotalAvatarsUpload.Add(ctx, 1, metric.WithAttributes(
		attribute.String("status", success),
	))
	avatar.UploadStatus = domain.StatusReady

	err = s.txManager.WithinTx(ctx, nil, func(ctx context.Context) error {

		if errTx := s.repository.Add(ctx, avatar); errTx != nil {
			return errTx
		}

		return s.outbox.Add(ctx, broker.AvatarsThumbnailsQueueName, &broker.AvatarUploadEvent{
			AvatarID: avatar.ID,
			UserID:   avatar.UserID,
			S3Key:    avatar.KeyS3,
		})
	})

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "tx failed")
		errD := s.s3.Delete(ctx, s3.AvatarsBucket, objectKey)
		if errD != nil {
			span.RecordError(errD)
			span.AddEvent("orphaned s3 object", trace.WithAttributes(attribute.String("s3.key", objectKey)))
			s.log.ErrorContext(ctx, "failed deleting avatar", slog.String("s3.key", objectKey), slog.Any(logger.Error, errD))
		}
		return nil, labelerrors.NewLabelError("AvatarService.Upload.Tx", err)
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

// Image returns the binary content of an avatar and its content type.
// The size selects the original file or a generated thumbnail; when the
// requested thumbnail is not available yet, the original is returned.
func (s *AvatarService) Image(ctx context.Context, id, size string) ([]byte, string, error) {
	avatar, err := s.repository.Get(ctx, id)
	if err != nil {
		return nil, "", err
	}

	key := avatar.KeyS3
	contentType := avatar.MimeType
	if size == domain.Size100 || size == domain.Size300 {
		if thumbKey := avatar.ThumbnailKeys[size]; thumbKey != "" {
			key = thumbKey
			contentType = "image/jpeg"
		}
	}

	data, err := s.s3.Download(ctx, s3.AvatarsBucket, key)
	if err != nil {
		return nil, "", labelerrors.NewLabelError("AvatarService.Image", err)
	}
	return data, contentType, nil
}

// Delete removes a single avatar by its id.
func (s *AvatarService) Delete(ctxD context.Context, id string) error {
	ctx, span := tracer.Start(ctxD, "AvatarService.Delete")
	defer span.End()
	avatar, err := s.repository.Get(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get avatar")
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
		span.RecordError(err)
		span.SetStatus(codes.Error, "tx failed")
		return labelerrors.NewLabelError("AvatarService.Delete.Tx", err)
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
