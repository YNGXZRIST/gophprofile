package service

import (
	"bytes"
	"context"
	"errors"
	"gophprofile/internal/domain"
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/s3"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func newTestService(repo *mockAvatarRepository, outbox *mockOutboxRepository, st *mockStorage, tx *mockTxManager) *AvatarService {
	return NewAvatarService(AvatarProp{
		Repository: repo,
		Outbox:     outbox,
		S3:         st,
		TxManager:  tx,
		Log:        slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
}

func TestUpload_SizeTooLarge(t *testing.T) {
	repo := &mockAvatarRepository{}
	outbox := &mockOutboxRepository{}
	st := &mockStorage{}
	tx := &mockTxManager{}
	svc := newTestService(repo, outbox, st, tx)

	got, err := svc.Upload(t.Context(), "user1", "a.png", "image/png", domain.MaxAvatarSize+1, bytes.NewReader(nil))

	if !errors.Is(err, domain.ErrFileTooLarge) {
		t.Fatalf("want ErrFileTooLarge, got %v", err)
	}
	if got != nil {
		t.Fatalf("want nil avatar, got %v", got)
	}
	if len(st.UploadCalls) != 0 {
		t.Fatalf("storage.Upload must not be called, got %d calls", len(st.UploadCalls))
	}
}

func TestUpload_BadMime(t *testing.T) {
	repo := &mockAvatarRepository{}
	outbox := &mockOutboxRepository{}
	st := &mockStorage{}
	tx := &mockTxManager{}
	svc := newTestService(repo, outbox, st, tx)

	got, err := svc.Upload(t.Context(), "user1", "a.gif", "image/gif", 10, bytes.NewReader(nil))

	if !errors.Is(err, domain.ErrInvalidContentType) {
		t.Fatalf("want ErrInvalidContentType, got %v", err)
	}
	if got != nil {
		t.Fatalf("want nil avatar, got %v", got)
	}
	if len(st.UploadCalls) != 0 {
		t.Fatalf("storage.Upload must not be called")
	}
}

func TestUpload_StorageError(t *testing.T) {
	repo := &mockAvatarRepository{}
	outbox := &mockOutboxRepository{}
	storageErr := errors.New("s3 down")
	st := &mockStorage{UploadFunc: func(ctx context.Context, bucket, key string, r io.ReadSeeker) error {
		return storageErr
	}}
	tx := &mockTxManager{}
	svc := newTestService(repo, outbox, st, tx)

	got, err := svc.Upload(t.Context(), "user1", "a.png", "image/png", 10, bytes.NewReader(nil))

	if !errors.Is(err, storageErr) {
		t.Fatalf("want storage error, got %v", err)
	}
	if got != nil {
		t.Fatalf("want nil avatar, got %v", got)
	}
	if len(st.UploadCalls) != 1 {
		t.Fatalf("storage.Upload must be called once")
	}
	if tx.WithinTxCalls != 0 {
		t.Fatalf("tx must not be started on storage error")
	}
}

func TestUpload_Success(t *testing.T) {
	repo := &mockAvatarRepository{AddFunc: func(ctx context.Context, avatar *domain.Avatar) error {
		avatar.ID = "avatar-123"
		return nil
	}}
	outbox := &mockOutboxRepository{}
	st := &mockStorage{}
	tx := &mockTxManager{}
	svc := newTestService(repo, outbox, st, tx)

	got, err := svc.Upload(t.Context(), "user1", "a.png", "image/png", 10, bytes.NewReader([]byte("data")))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("want avatar, got nil")
	}
	if got.UploadStatus != domain.StatusReady {
		t.Fatalf("want UploadStatus %q, got %q", domain.StatusReady, got.UploadStatus)
	}
	if got.ID != "avatar-123" {
		t.Fatalf("want ID set by repo, got %q", got.ID)
	}
	if len(st.UploadCalls) != 1 || st.UploadCalls[0].Bucket != s3.AvatarsBucket {
		t.Fatalf("storage.Upload not called with avatars bucket: %+v", st.UploadCalls)
	}
	if len(repo.AddCalls) != 1 {
		t.Fatalf("repo.Add must be called once, got %d", len(repo.AddCalls))
	}
	if len(outbox.AddCalls) != 1 {
		t.Fatalf("outbox.Add must be called once, got %d", len(outbox.AddCalls))
	}
	call := outbox.AddCalls[0]
	if call.Queue != broker.AvatarsThumbnailsQueueName {
		t.Fatalf("want queue %q, got %q", broker.AvatarsThumbnailsQueueName, call.Queue)
	}
	evt, ok := call.Payload.(*broker.AvatarUploadEvent)
	if !ok {
		t.Fatalf("want *AvatarUploadEvent, got %T", call.Payload)
	}
	if evt.AvatarID != "avatar-123" {
		t.Fatalf("want event AvatarID avatar-123, got %q", evt.AvatarID)
	}
	if evt.UserID != "user1" || evt.S3Key != got.KeyS3 {
		t.Fatalf("event fields mismatch: %+v", evt)
	}
}

func TestUpload_TxError(t *testing.T) {
	repo := &mockAvatarRepository{}
	outbox := &mockOutboxRepository{}
	st := &mockStorage{}
	txErr := errors.New("tx failed")
	tx := &mockTxManager{WithinTxFunc: failingTx(txErr)}
	svc := newTestService(repo, outbox, st, tx)

	got, err := svc.Upload(t.Context(), "user1", "a.png", "image/png", 10, bytes.NewReader(nil))

	if !errors.Is(err, txErr) {
		t.Fatalf("want tx error propagated, got %v", err)
	}
	if got != nil {
		t.Fatalf("want nil avatar, got %v", got)
	}
	if tx.WithinTxCalls != 1 {
		t.Fatalf("WithinTx must be called once")
	}
}

func TestDelete_GetError(t *testing.T) {
	getErr := errors.New("boom")
	repo := &mockAvatarRepository{GetFunc: func(ctx context.Context, id string) (*domain.Avatar, error) {
		return nil, getErr
	}}
	tx := &mockTxManager{}
	svc := newTestService(repo, &mockOutboxRepository{}, &mockStorage{}, tx)

	err := svc.Delete(t.Context(), "id1")

	if !errors.Is(err, getErr) {
		t.Fatalf("want get error, got %v", err)
	}
	if tx.WithinTxCalls != 0 {
		t.Fatalf("tx must not run on get error")
	}
}

func TestDelete_Success(t *testing.T) {
	avatar := &domain.Avatar{
		ID:            "id1",
		KeyS3:         "user1/abc/a.png",
		ThumbnailKeys: domain.ThumbnailKeys{"small": "user1/abc/small.png"},
	}
	repo := &mockAvatarRepository{GetFunc: func(ctx context.Context, id string) (*domain.Avatar, error) {
		return avatar, nil
	}}
	outbox := &mockOutboxRepository{}
	tx := &mockTxManager{}
	svc := newTestService(repo, outbox, &mockStorage{}, tx)

	err := svc.Delete(t.Context(), "id1")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.DeleteCalls) != 1 || repo.DeleteCalls[0] != "id1" {
		t.Fatalf("repo.Delete not called with id1: %+v", repo.DeleteCalls)
	}
	if len(outbox.AddCalls) != 1 {
		t.Fatalf("outbox.Add must be called once")
	}
	call := outbox.AddCalls[0]
	if call.Queue != broker.AvatarsDeletionsQueueName {
		t.Fatalf("want queue %q, got %q", broker.AvatarsDeletionsQueueName, call.Queue)
	}
	evt, ok := call.Payload.(*broker.AvatarDeleteEvent)
	if !ok {
		t.Fatalf("want *AvatarDeleteEvent, got %T", call.Payload)
	}
	if evt.AvatarID != "id1" {
		t.Fatalf("want event AvatarID id1, got %q", evt.AvatarID)
	}
	if len(evt.S3Keys) != 2 {
		t.Fatalf("want 2 s3 keys, got %v", evt.S3Keys)
	}
	if !contains(evt.S3Keys, "user1/abc/a.png") || !contains(evt.S3Keys, "user1/abc/small.png") {
		t.Fatalf("s3 keys missing expected entries: %v", evt.S3Keys)
	}
}

func TestDelete_TxError(t *testing.T) {
	avatar := &domain.Avatar{ID: "id1", KeyS3: "k"}
	repo := &mockAvatarRepository{GetFunc: func(ctx context.Context, id string) (*domain.Avatar, error) {
		return avatar, nil
	}}
	txErr := errors.New("tx boom")
	tx := &mockTxManager{WithinTxFunc: failingTx(txErr)}
	svc := newTestService(repo, &mockOutboxRepository{}, &mockStorage{}, tx)

	err := svc.Delete(t.Context(), "id1")

	if !errors.Is(err, txErr) {
		t.Fatalf("want tx error, got %v", err)
	}
}

func TestGet_PassThrough(t *testing.T) {
	want := &domain.Avatar{ID: "x"}
	repo := &mockAvatarRepository{GetFunc: func(ctx context.Context, id string) (*domain.Avatar, error) {
		return want, nil
	}}
	svc := newTestService(repo, &mockOutboxRepository{}, &mockStorage{}, &mockTxManager{})

	got, err := svc.Get(t.Context(), "x")
	if err != nil || got != want {
		t.Fatalf("Get pass-through failed: got %v err %v", got, err)
	}
	if len(repo.GetCalls) != 1 || repo.GetCalls[0] != "x" {
		t.Fatalf("repo.Get not called with x: %+v", repo.GetCalls)
	}
}

func TestMetadata_PassThrough(t *testing.T) {
	metaErr := errors.New("no")
	repo := &mockAvatarRepository{GetFunc: func(ctx context.Context, id string) (*domain.Avatar, error) {
		return nil, metaErr
	}}
	svc := newTestService(repo, &mockOutboxRepository{}, &mockStorage{}, &mockTxManager{})

	got, err := svc.Metadata(t.Context(), "y")
	if got != nil || !errors.Is(err, metaErr) {
		t.Fatalf("Metadata pass-through failed: got %v err %v", got, err)
	}
	if len(repo.GetCalls) != 1 || repo.GetCalls[0] != "y" {
		t.Fatalf("repo.Get not called with y: %+v", repo.GetCalls)
	}
}

func TestGetUserAvatar_PassThrough(t *testing.T) {
	want := &domain.Avatar{ID: "ua"}
	repo := &mockAvatarRepository{GetByUserFunc: func(ctx context.Context, userID string) (*domain.Avatar, error) {
		return want, nil
	}}
	svc := newTestService(repo, &mockOutboxRepository{}, &mockStorage{}, &mockTxManager{})

	got, err := svc.GetUserAvatar(t.Context(), "user1")
	if err != nil || got != want {
		t.Fatalf("GetUserAvatar pass-through failed: got %v err %v", got, err)
	}
	if len(repo.GetByUserCalls) != 1 || repo.GetByUserCalls[0] != "user1" {
		t.Fatalf("repo.GetByUser not called with user1: %+v", repo.GetByUserCalls)
	}
}

func TestListUserAvatars_PassThrough(t *testing.T) {
	want := []domain.Avatar{{ID: "1"}, {ID: "2"}}
	repo := &mockAvatarRepository{ListByUserFunc: func(ctx context.Context, userID string) ([]domain.Avatar, error) {
		return want, nil
	}}
	svc := newTestService(repo, &mockOutboxRepository{}, &mockStorage{}, &mockTxManager{})

	got, err := svc.ListUserAvatars(t.Context(), "user1")
	if err != nil || len(got) != 2 {
		t.Fatalf("ListUserAvatars pass-through failed: got %v err %v", got, err)
	}
	if len(repo.ListByUserCalls) != 1 || repo.ListByUserCalls[0] != "user1" {
		t.Fatalf("repo.ListByUser not called with user1: %+v", repo.ListByUserCalls)
	}
}

func TestDeleteUserAvatar_GetByUserError(t *testing.T) {
	getErr := errors.New("no avatar")
	repo := &mockAvatarRepository{GetByUserFunc: func(ctx context.Context, userID string) (*domain.Avatar, error) {
		return nil, getErr
	}}
	tx := &mockTxManager{}
	svc := newTestService(repo, &mockOutboxRepository{}, &mockStorage{}, tx)

	err := svc.DeleteUserAvatar(t.Context(), "user1")
	if !errors.Is(err, getErr) {
		t.Fatalf("want getbyuser error, got %v", err)
	}
	if len(repo.DeleteCalls) != 0 {
		t.Fatalf("repo.Delete must not be called")
	}
}

func TestDeleteUserAvatar_Success(t *testing.T) {
	avatar := &domain.Avatar{ID: "id9", KeyS3: "k9"}
	repo := &mockAvatarRepository{GetByUserFunc: func(ctx context.Context, userID string) (*domain.Avatar, error) {
		return avatar, nil
	}, GetFunc: func(ctx context.Context, id string) (*domain.Avatar, error) {
		return avatar, nil
	}}
	outbox := &mockOutboxRepository{}
	tx := &mockTxManager{}
	svc := newTestService(repo, outbox, &mockStorage{}, tx)

	err := svc.DeleteUserAvatar(t.Context(), "user1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.DeleteCalls) != 1 || repo.DeleteCalls[0] != "id9" {
		t.Fatalf("Delete not delegated with id9: %+v", repo.DeleteCalls)
	}
	if len(outbox.AddCalls) != 1 || outbox.AddCalls[0].Queue != broker.AvatarsDeletionsQueueName {
		t.Fatalf("outbox deletion not enqueued: %+v", outbox.AddCalls)
	}
}

func TestValidateAvatar(t *testing.T) {
	tests := []struct {
		name     string
		mimeType string
		size     int64
		want     error
	}{
		{"too large", "image/png", domain.MaxAvatarSize + 1, domain.ErrFileTooLarge},
		{"bad mime", "image/gif", 10, domain.ErrInvalidContentType},
		{"ok jpeg", "image/jpeg", 10, nil},
		{"ok png", "image/png", domain.MaxAvatarSize, nil},
		{"ok webp", "image/webp", 1, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAvatar(tt.mimeType, tt.size)
			if !errors.Is(err, tt.want) {
				t.Fatalf("validateAvatar(%q, %d) = %v, want %v", tt.mimeType, tt.size, err, tt.want)
			}
		})
	}
}

func TestNewObjectKey(t *testing.T) {
	k1, err := newObjectKey("user1", "a.png")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(k1, "user1/") {
		t.Fatalf("key must be prefixed with userID: %q", k1)
	}
	parts := strings.Split(k1, "/")
	if len(parts) != 3 {
		t.Fatalf("want 3 path segments, got %d (%q)", len(parts), k1)
	}
	if parts[2] != "a.png" {
		t.Fatalf("want filename as last segment, got %q", parts[2])
	}
	k2, err := newObjectKey("user1", "a.png")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if k1 == k2 {
		t.Fatalf("keys must be unique, both %q", k1)
	}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
