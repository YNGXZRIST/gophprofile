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
	UserId           string
	FileName         string
	MimeType         string
	SizeBytes        int64
	KeyS3            string
	ThumbnailKeyS3   string
	UploadStatus     string
	ProcessingStatus string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        time.Time
}
