package domain

import "errors"

var (
	ErrNotFound           = errors.New("avatar not found")
	ErrInvalidContentType = errors.New("unsupported content type")
	ErrFileTooLarge       = errors.New("file exceeds max size")
	ErrEmptyFile          = errors.New("empty file")
	ErrInvalidUserID      = errors.New("invalid user id")
)
