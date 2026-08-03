package domain

import (
	"context"
	"io"
)

// AvatarRepository is the persistence port for avatar metadata. Add fills in
// the generated identifier and timestamps on the passed avatar. Get, Delete
// and GetByUser report ErrNotFound when no live (not soft-deleted) row
// matches, while ListByUser returns an empty slice rather than an error for a
// user without avatars. Soft-deleted rows are invisible to every method.
type AvatarRepository interface {
	Add(ctx context.Context, a *Avatar) error
	Get(ctx context.Context, id string) (*Avatar, error)
	Delete(ctx context.Context, id string) error
	GetByUser(ctx context.Context, userID string) (*Avatar, error)
	ListByUser(ctx context.Context, userID string) ([]Avatar, error)
}

// Storage is the object storage port for the avatar binaries. Put overwrites
// any object already stored under key and may rewind the reader, which is why
// it takes an io.ReadSeeker. The reader returned by Get must be closed by the
// caller. Implementations are expected to treat deleting a missing key as
// success.
type Storage interface {
	Put(ctx context.Context, key string, r io.ReadSeeker, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// Publisher is the outbound messaging port used to hand an avatar off for
// asynchronous thumbnail generation. PublishThumbnail only enqueues the
// request and returns before any thumbnail exists.
type Publisher interface {
	PublishThumbnail(ctx context.Context, avatarID string) error
}
