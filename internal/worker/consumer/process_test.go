package consumer

import (
	"context"
	"errors"
	"gophprofile/internal/domain"
	"io"
	"testing"
)

func TestResize_Success(t *testing.T) {
	pngBytes := validPNG(t)
	avatar := &mockAvatarRepo{}
	s3 := &mockStorage{
		downloadFn: func(ctx context.Context, bucket, key string) ([]byte, error) {
			return pngBytes, nil
		},
		uploadFn: func(ctx context.Context, bucket, key string, r io.ReadSeeker) error {
			return nil
		},
	}
	c := &Consumer{avatar: avatar, s3: s3, log: testLogger()}

	body := []byte(`{"avatar_id":"a1","user_id":"u1","s3_key":"key1"}`)
	if err := c.resize(context.Background(), body); err != nil {
		t.Fatalf("resize returned error: %v", err)
	}

	if !avatar.hasStatus(domain.StatusRunning) {
		t.Errorf("expected StatusRunning to be set")
	}
	if avatar.hasStatus(domain.StatusFailed) {
		t.Errorf("did not expect StatusFailed to be set")
	}
	if !avatar.processedCalled {
		t.Fatalf("expected SetProcessed to be called")
	}
	if avatar.processedID != "a1" {
		t.Errorf("processed id = %q, want a1", avatar.processedID)
	}
	if avatar.processedWidth != 10 || avatar.processedHeight != 10 {
		t.Errorf("processed size = %dx%d, want 10x10", avatar.processedWidth, avatar.processedHeight)
	}
	if len(avatar.processedKeys) != 2 {
		t.Fatalf("processed keys len = %d, want 2", len(avatar.processedKeys))
	}
	for _, label := range []string{"100x100", "300x300"} {
		if _, ok := avatar.processedKeys[label]; !ok {
			t.Errorf("missing thumbnail key for label %q", label)
		}
	}
	if len(s3.uploadedKeys) != 2 {
		t.Errorf("uploaded keys = %d, want 2", len(s3.uploadedKeys))
	}
}

func TestResize_UnmarshalError(t *testing.T) {
	avatar := &mockAvatarRepo{}
	c := &Consumer{avatar: avatar, s3: &mockStorage{}, log: testLogger()}

	err := c.resize(context.Background(), []byte("{not-json"))
	if err == nil {
		t.Fatalf("expected error on bad json")
	}
	if avatar.hasStatus(domain.StatusRunning) {
		t.Errorf("SetStatus should not be called on unmarshal error")
	}
}

func TestResize_SetRunningError(t *testing.T) {
	avatar := &mockAvatarRepo{
		setStatusFn: func(ctx context.Context, id, status string) error {
			return errors.New("db down")
		},
	}
	c := &Consumer{avatar: avatar, s3: &mockStorage{}, log: testLogger()}

	err := c.resize(context.Background(), []byte(`{"avatar_id":"a1","s3_key":"k"}`))
	if err == nil {
		t.Fatalf("expected error when SetStatus running fails")
	}
}

func TestResize_DownloadError(t *testing.T) {
	avatar := &mockAvatarRepo{}
	s3 := &mockStorage{
		downloadFn: func(ctx context.Context, bucket, key string) ([]byte, error) {
			return nil, errors.New("download failed")
		},
	}
	c := &Consumer{avatar: avatar, s3: s3, log: testLogger()}

	err := c.resize(context.Background(), []byte(`{"avatar_id":"a1","s3_key":"k"}`))
	if err == nil {
		t.Fatalf("expected error on download failure")
	}
	if !avatar.hasStatus(domain.StatusFailed) {
		t.Errorf("expected StatusFailed to be set")
	}
}

func TestResize_DecodeError(t *testing.T) {
	avatar := &mockAvatarRepo{}
	s3 := &mockStorage{
		downloadFn: func(ctx context.Context, bucket, key string) ([]byte, error) {
			return []byte("not-an-image"), nil
		},
	}
	c := &Consumer{avatar: avatar, s3: s3, log: testLogger()}

	err := c.resize(context.Background(), []byte(`{"avatar_id":"a1","s3_key":"k"}`))
	if err == nil {
		t.Fatalf("expected error on decode failure")
	}
	if !avatar.hasStatus(domain.StatusFailed) {
		t.Errorf("expected StatusFailed to be set")
	}
}

func TestResize_UploadError(t *testing.T) {
	avatar := &mockAvatarRepo{}
	s3 := &mockStorage{
		downloadFn: func(ctx context.Context, bucket, key string) ([]byte, error) {
			return validPNG(t), nil
		},
		uploadFn: func(ctx context.Context, bucket, key string, r io.ReadSeeker) error {
			return errors.New("upload failed")
		},
	}
	c := &Consumer{avatar: avatar, s3: s3, log: testLogger()}

	err := c.resize(context.Background(), []byte(`{"avatar_id":"a1","s3_key":"k"}`))
	if err == nil {
		t.Fatalf("expected error on upload failure")
	}
	if !avatar.hasStatus(domain.StatusFailed) {
		t.Errorf("expected StatusFailed to be set")
	}
	if avatar.processedCalled {
		t.Errorf("SetProcessed should not be called when processing fails")
	}
}

func TestResize_SetProcessedError(t *testing.T) {
	avatar := &mockAvatarRepo{
		setProcessedFn: func(ctx context.Context, id string, width, height int, thumbnails domain.ThumbnailKeys) error {
			return errors.New("persist failed")
		},
	}
	s3 := &mockStorage{
		downloadFn: func(ctx context.Context, bucket, key string) ([]byte, error) {
			return validPNG(t), nil
		},
	}
	c := &Consumer{avatar: avatar, s3: s3, log: testLogger()}

	err := c.resize(context.Background(), []byte(`{"avatar_id":"a1","s3_key":"k"}`))
	if err == nil {
		t.Fatalf("expected error when SetProcessed fails")
	}
}
