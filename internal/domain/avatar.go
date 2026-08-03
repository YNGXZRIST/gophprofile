// Package domain holds the core avatar model, the shared status and size
// vocabulary, the sentinel errors returned across layers, and the port
// interfaces (repository, storage, publisher) that outer layers implement.
package domain

import "time"

// Processing statuses describe the lifecycle of the background thumbnail job
// stored in Avatar.ProcessingStatus: it starts as StatusPending, moves to
// StatusRunning or StatusProcessing while the worker is generating
// thumbnails, and ends as StatusSuccess or StatusFailed.
const (
	StatusPending    = "pending"
	StatusRunning    = "running"
	StatusSuccess    = "success"
	StatusFailed     = "failed"
	StatusProcessing = "processing"
)

// Upload statuses describe the lifecycle of the binary in object storage,
// stored in Avatar.UploadStatus: StatusUploading is set when the row is
// created and the object is not yet fully written, StatusReady once the
// upload completed and the file can be served.
const (
	StatusUploading = "uploading"
	StatusReady     = "ready"
)

// MaxAvatarSize is the maximum allowed size of an uploaded avatar in bytes.
const MaxAvatarSize = 10 << 20

// Size labels name the rendition variants of a single avatar. SizeOriginal
// refers to the untouched upload addressed by Avatar.KeyS3, while Size100 and
// Size300 are the generated thumbnails keyed under Avatar.ThumbnailKeys.
const (
	SizeOriginal = "original"
	Size100      = "100x100"
	Size300      = "300x300"
)

// Avatar is a user's uploaded image together with its storage keys and
// lifecycle state. KeyS3 addresses the original object and ThumbnailKeys the
// generated renditions; UploadStatus tracks whether the binary has landed in
// storage and ProcessingStatus whether thumbnails have been produced. Width
// and Height stay nil until processing succeeds, and DeletedAt is set instead
// of removing the row, so a non-nil DeletedAt means the avatar is gone as far
// as callers are concerned.
type Avatar struct {
	ID               string
	UserID           string
	FileName         string
	MimeType         string
	SizeBytes        int64
	KeyS3            string
	ThumbnailKeys    ThumbnailKeys
	UploadStatus     string
	ProcessingStatus string
	Width            *int
	Height           *int
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        *time.Time
}

// ThumbnailKeys maps a thumbnail size label to its object key in S3.
type ThumbnailKeys map[string]string
