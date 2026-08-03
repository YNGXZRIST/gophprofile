package broker

// AvatarUploadEvent is the JSON payload published to the thumbnails queue after
// an original avatar has been stored, telling the worker which object to fetch
// from S3 and resize.
type AvatarUploadEvent struct {
	AvatarID string `json:"avatar_id"`
	UserID   string `json:"user_id"`
	S3Key    string `json:"s3_key"`
}

// AvatarDeleteEvent is the JSON payload published to the deletions queue,
// listing every S3 object (original and derived thumbnails) that the worker
// must remove for the avatar.
type AvatarDeleteEvent struct {
	AvatarID string   `json:"avatar_id"`
	S3Keys   []string `json:"s3_keys"`
}
