package domain

import "errors"

var (
	// ErrNotFound is returned when no live avatar matches the requested
	// identifier or user, including when the row exists but was soft-deleted.
	// Handlers translate it into 404.
	ErrNotFound = errors.New("avatar not found")
	// ErrInvalidContentType is returned when the uploaded file's MIME type is
	// not among the image types the service accepts.
	ErrInvalidContentType = errors.New("unsupported content type")
	// ErrFileTooLarge is returned when the upload exceeds MaxAvatarSize.
	ErrFileTooLarge = errors.New("file exceeds max size")
	// ErrEmptyFile is returned when the upload carries no bytes at all.
	ErrEmptyFile = errors.New("empty file")
	// ErrInvalidUserID is returned when the user identifier is missing or is
	// not a well-formed UUID.
	ErrInvalidUserID = errors.New("invalid user id")
)
