package domain

import "time"

const (
	StatusPending    = "pending"
	StatusRunning    = "running"
	StatusSuccess    = "success"
	StatusFailed     = "failed"
	StatusProcessing = "processing"
)
const (
	StatusUploading = "uploading"
	StatusReady     = "ready"
)

// MaxAvatarSize is the maximum allowed size of an uploaded avatar in bytes.
const MaxAvatarSize = 10 << 20

const (
	SizeOriginal = "original"
	Size100      = "100x100"
	Size300      = "300x300"
)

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
