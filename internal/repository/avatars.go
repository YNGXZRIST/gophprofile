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

type AvatarRepository struct {
	base
}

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

func (a *AvatarRepository) Get(ctx context.Context, id string) (*domain.Avatar, error) {
	return a.getOne(ctx, labelRepository+".Avatar.Get", avatarsGetByIdQuery, id)
}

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

func (a *AvatarRepository) GetByUser(ctx context.Context, userID string) (*domain.Avatar, error) {
	return a.getOne(ctx, labelRepository+".Avatar.GetByUser", avatarsGetByUserQuery, userID)
}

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
