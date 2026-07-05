package domain

import "time"

const (
	StatusPending = "pending"
	StatusRunning = "running"
	StatusSuccess = "success"
	StatusFailed  = "failed"
)
const (
	StatusUploading = "uploading"
	StatusReady     = "ready"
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
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        *time.Time
}

// ThumbnailKeys maps a thumbnail size label to its object key in S3.
type ThumbnailKeys map[string]string
