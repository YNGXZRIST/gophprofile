package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"gophprofile/internal/domain"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/errors/labelerrors"
)

const avatarsGetByUserQuery = `SELECT id,user_id,file_name,mime_type,size_bytes,s3_key,thumbnail_s3_keys,upload_status,processing_status,created_at,updated_at,width,height FROM avatars WHERE user_id = $1 AND deleted_at IS NULL`
const avatarsGetByIdQuery = `SELECT id,user_id,file_name,mime_type,size_bytes,s3_key,thumbnail_s3_keys,upload_status,processing_status,created_at,updated_at,width,height FROM avatars WHERE id = $1 AND deleted_at IS NULL`
const avatarsAddQuery = `INSERT INTO avatars (user_id,file_name,mime_type,size_bytes,s3_key,thumbnail_s3_keys,upload_status,processing_status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id,created_at,updated_at`
const avatarsDeleteQuery = `UPDATE avatars SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
const avatarsSetProcessedQuery = `UPDATE avatars SET width = $1, height = $2, thumbnail_s3_keys = $3, processing_status = $4, updated_at = NOW() WHERE id = $5 AND deleted_at IS NULL`
const avatarsSetStatusQuery = `UPDATE avatars SET processing_status = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`

// AvatarRepository is the PostgreSQL implementation of domain.AvatarRepository.
// Deletion is soft: rows keep a deleted_at timestamp and every read and update
// skips them, so a deleted avatar behaves as if it were absent.
type AvatarRepository struct {
	base
}

// NewAvatarRepository returns an AvatarRepository that issues its queries on
// conn, or on the transaction found in the context when there is one.
func NewAvatarRepository(conn *conn.DB) *AvatarRepository {
	return &AvatarRepository{base: base{conn}}
}
func (a *AvatarRepository) getOne(ctx context.Context, label, query string, args ...any) (*domain.Avatar, error) {
	avatar, err := scanAvatar(a.q(ctx).QueryRowContext(ctx, query, args...))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, labelerrors.NewLabelError(label, err)
	}
	return &avatar, nil
}

// Add inserts the avatar and writes the generated ID, CreatedAt and UpdatedAt
// back into the passed struct, so the argument is modified on success.
// ThumbnailKeys are stored as JSON and left NULL when the map is empty.
// Failures are returned as labelled errors.
func (a *AvatarRepository) Add(ctx context.Context, avatar *domain.Avatar) error {
	var thumbnails []byte
	if len(avatar.ThumbnailKeys) > 0 {
		data, err := json.Marshal(avatar.ThumbnailKeys)
		if err != nil {
			return labelerrors.NewLabelError(labelRepository+".Avatar.Add.Thumbnails", err)
		}
		thumbnails = data
	}
	err := a.q(ctx).QueryRowContext(ctx, avatarsAddQuery,
		avatar.UserID,
		avatar.FileName,
		avatar.MimeType,
		avatar.SizeBytes,
		avatar.KeyS3,
		thumbnails,
		avatar.UploadStatus,
		avatar.ProcessingStatus,
	).Scan(&avatar.ID, &avatar.CreatedAt, &avatar.UpdatedAt)
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Avatar.Add", err)
	}
	return nil
}

// Get loads a single avatar by its identifier. It returns domain.ErrNotFound
// when no such row exists or it was soft-deleted, and a labelled error for any
// other query or scan failure.
func (a *AvatarRepository) Get(ctx context.Context, id string) (*domain.Avatar, error) {
	return a.getOne(ctx, labelRepository+".Avatar.Get", avatarsGetByIdQuery, id)
}

// SetProcessed records the outcome of a successful thumbnail job: it stores
// the source dimensions and the generated thumbnail keys and moves the
// processing status to domain.StatusSuccess. It returns domain.ErrNotFound if
// no live row was updated, and a labelled error on serialization or query
// failure.
func (a *AvatarRepository) SetProcessed(ctx context.Context, id string, width, height int, thumbnails domain.ThumbnailKeys) error {
	data, err := json.Marshal(thumbnails)
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Avatar.SetProcessed.Thumbnails", err)
	}
	res, err := a.q(ctx).ExecContext(ctx, avatarsSetProcessedQuery, width, height, data, domain.StatusSuccess, id)
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Avatar.SetProcessed", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Avatar.SetProcessed.Rows", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// SetStatus overwrites only the processing status of a live avatar, typically
// to mark a job as running or failed without touching its dimensions or
// thumbnails. It returns domain.ErrNotFound if no row was updated.
func (a *AvatarRepository) SetStatus(ctx context.Context, id, status string) error {
	res, err := a.q(ctx).ExecContext(ctx, avatarsSetStatusQuery, status, id)
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Avatar.SetStatus", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Avatar.SetStatus.Rows", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Delete soft-deletes the avatar by stamping deleted_at, hiding it from every
// subsequent read while leaving the row and the stored objects in place. It
// returns domain.ErrNotFound when the avatar does not exist or was already
// deleted, which makes repeated deletes distinguishable rather than silent.
func (a *AvatarRepository) Delete(ctx context.Context, id string) error {
	res, err := a.q(ctx).ExecContext(ctx, avatarsDeleteQuery, id)
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Avatar.Delete", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return labelerrors.NewLabelError(labelRepository+".Avatar.Delete.Rows", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// GetByUser returns one live avatar belonging to the user. When the user owns
// several, the database picks which one is returned, so callers that need a
// specific avatar should use Get. It returns domain.ErrNotFound if the user
// has none.
func (a *AvatarRepository) GetByUser(ctx context.Context, userID string) (*domain.Avatar, error) {
	return a.getOne(ctx, labelRepository+".Avatar.GetByUser", avatarsGetByUserQuery, userID)
}

// ListByUser returns every live avatar of the user in unspecified order. A
// user without avatars yields a nil slice and a nil error rather than
// domain.ErrNotFound.
func (a *AvatarRepository) ListByUser(ctx context.Context, userID string) ([]domain.Avatar, error) {
	return queryRows(ctx, a.q(ctx), labelRepository+".Avatar.ListByUser", avatarsGetByUserQuery, scanAvatar, userID)
}

func scanAvatar(s scanner) (domain.Avatar, error) {
	var avatar domain.Avatar
	var thumbnails []byte
	err := s.Scan(
		&avatar.ID,
		&avatar.UserID,
		&avatar.FileName,
		&avatar.MimeType,
		&avatar.SizeBytes,
		&avatar.KeyS3,
		&thumbnails,
		&avatar.UploadStatus,
		&avatar.ProcessingStatus,
		&avatar.CreatedAt,
		&avatar.UpdatedAt,
		&avatar.Width,
		&avatar.Height,
	)
	if err != nil {
		return domain.Avatar{}, err
	}
	if len(thumbnails) > 0 {
		if err := json.Unmarshal(thumbnails, &avatar.ThumbnailKeys); err != nil {
			return domain.Avatar{}, err
		}
	}
	return avatar, nil
}
