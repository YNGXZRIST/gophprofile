package repository

import (
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"gophprofile/internal/domain"
	"gophprofile/internal/shared/db/conn"

	"github.com/DATA-DOG/go-sqlmock"
)

func newAvatarRepo(t *testing.T) (*AvatarRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("sqlmock expectations not met: %v", err)
		}
	})
	return NewAvatarRepository(&conn.DB{DB: db}), mock
}

func avatarColumns() []string {
	return []string{
		"id", "user_id", "file_name", "mime_type", "size_bytes", "s3_key",
		"thumbnail_s3_keys", "upload_status", "processing_status",
		"created_at", "updated_at", "width", "height",
	}
}

func avatarRow(thumbnails []byte) *sqlmock.Rows {
	now := time.Now()
	w, h := 100, 200
	return sqlmock.NewRows(avatarColumns()).AddRow(
		"a1", "u1", "file.png", "image/png", int64(1024), "s3/key",
		thumbnails, domain.StatusReady, domain.StatusSuccess,
		now, now, w, h,
	)
}

func TestAvatarRepository_Add(t *testing.T) {
	t.Run("success_without_thumbnails", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		now := time.Now()
		mock.ExpectQuery(regexp.QuoteMeta(avatarsAddQuery)).
			WithArgs("u1", "file.png", "image/png", int64(1024), "s3/key", sqlmock.AnyArg(), domain.StatusUploading, domain.StatusPending).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow("new-id", now, now))

		av := &domain.Avatar{
			UserID: "u1", FileName: "file.png", MimeType: "image/png",
			SizeBytes: 1024, KeyS3: "s3/key",
			UploadStatus: domain.StatusUploading, ProcessingStatus: domain.StatusPending,
		}
		if err := repo.Add(t.Context(), av); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
		if av.ID != "new-id" {
			t.Fatalf("Add() ID = %q, want new-id", av.ID)
		}
	})

	t.Run("success_with_thumbnails", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		now := time.Now()
		mock.ExpectQuery(regexp.QuoteMeta(avatarsAddQuery)).
			WithArgs("u1", "file.png", "image/png", int64(1024), "s3/key", sqlmock.AnyArg(), domain.StatusUploading, domain.StatusPending).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow("new-id", now, now))

		av := &domain.Avatar{
			UserID: "u1", FileName: "file.png", MimeType: "image/png",
			SizeBytes: 1024, KeyS3: "s3/key",
			ThumbnailKeys:    domain.ThumbnailKeys{"small": "k1"},
			UploadStatus:     domain.StatusUploading,
			ProcessingStatus: domain.StatusPending,
		}
		if err := repo.Add(t.Context(), av); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	})

	t.Run("db_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(avatarsAddQuery)).
			WillReturnError(errors.New("boom"))

		err := repo.Add(t.Context(), &domain.Avatar{UserID: "u1"})
		if err == nil {
			t.Fatal("Add() error = nil, want non-nil")
		}
	})
}

func TestAvatarRepository_Get(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(avatarsGetByIdQuery)).
			WithArgs("a1").
			WillReturnRows(avatarRow([]byte(`{"small":"k1"}`)))

		got, err := repo.Get(t.Context(), "a1")
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		if got.ID != "a1" || got.ThumbnailKeys["small"] != "k1" {
			t.Fatalf("Get() = %+v, unexpected", got)
		}
		if got.Width == nil || *got.Width != 100 {
			t.Fatalf("Get() width = %v, want 100", got.Width)
		}
	})

	t.Run("no_rows_returns_not_found", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(avatarsGetByIdQuery)).
			WithArgs("missing").
			WillReturnError(sql.ErrNoRows)

		_, err := repo.Get(t.Context(), "missing")
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Get() error = %v, want ErrNotFound", err)
		}
	})

	t.Run("generic_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(avatarsGetByIdQuery)).
			WithArgs("a1").
			WillReturnError(errors.New("boom"))

		_, err := repo.Get(t.Context(), "a1")
		if err == nil || errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Get() error = %v, want generic error", err)
		}
	})

	t.Run("invalid_thumbnail_json", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(avatarsGetByIdQuery)).
			WithArgs("a1").
			WillReturnRows(avatarRow([]byte(`{not-json`)))

		_, err := repo.Get(t.Context(), "a1")
		if err == nil || errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Get() error = %v, want unmarshal error", err)
		}
	})
}

func TestAvatarRepository_GetByUser(t *testing.T) {
	repo, mock := newAvatarRepo(t)
	mock.ExpectQuery(regexp.QuoteMeta(avatarsGetByUserQuery)).
		WithArgs("u1").
		WillReturnRows(avatarRow(nil))

	got, err := repo.GetByUser(t.Context(), "u1")
	if err != nil {
		t.Fatalf("GetByUser() error = %v", err)
	}
	if got.UserID != "u1" {
		t.Fatalf("GetByUser() userID = %q, want u1", got.UserID)
	}
	if got.ThumbnailKeys != nil {
		t.Fatalf("GetByUser() thumbnails = %v, want nil", got.ThumbnailKeys)
	}
}

func TestAvatarRepository_ListByUser(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		now := time.Now()
		rows := sqlmock.NewRows(avatarColumns()).
			AddRow("a1", "u1", "f1.png", "image/png", int64(1), "k1", []byte(`{"s":"t1"}`), domain.StatusReady, domain.StatusSuccess, now, now, nil, nil).
			AddRow("a2", "u1", "f2.png", "image/png", int64(2), "k2", nil, domain.StatusReady, domain.StatusSuccess, now, now, nil, nil)
		mock.ExpectQuery(regexp.QuoteMeta(avatarsGetByUserQuery)).
			WithArgs("u1").
			WillReturnRows(rows)

		got, err := repo.ListByUser(t.Context(), "u1")
		if err != nil {
			t.Fatalf("ListByUser() error = %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("ListByUser() len = %d, want 2", len(got))
		}
		if got[0].ThumbnailKeys["s"] != "t1" {
			t.Fatalf("ListByUser() thumbnails = %v", got[0].ThumbnailKeys)
		}
	})

	t.Run("query_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(avatarsGetByUserQuery)).
			WithArgs("u1").
			WillReturnError(errors.New("boom"))

		_, err := repo.ListByUser(t.Context(), "u1")
		if err == nil {
			t.Fatal("ListByUser() error = nil, want non-nil")
		}
	})

	t.Run("scan_error_invalid_json", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		now := time.Now()
		rows := sqlmock.NewRows(avatarColumns()).
			AddRow("a1", "u1", "f1.png", "image/png", int64(1), "k1", []byte(`{bad`), domain.StatusReady, domain.StatusSuccess, now, now, nil, nil)
		mock.ExpectQuery(regexp.QuoteMeta(avatarsGetByUserQuery)).
			WithArgs("u1").
			WillReturnRows(rows)

		_, err := repo.ListByUser(t.Context(), "u1")
		if err == nil {
			t.Fatal("ListByUser() error = nil, want scan error")
		}
	})

	t.Run("rows_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		now := time.Now()
		rows := sqlmock.NewRows(avatarColumns()).
			AddRow("a1", "u1", "f1.png", "image/png", int64(1), "k1", nil, domain.StatusReady, domain.StatusSuccess, now, now, nil, nil).
			RowError(0, errors.New("row boom"))
		mock.ExpectQuery(regexp.QuoteMeta(avatarsGetByUserQuery)).
			WithArgs("u1").
			WillReturnRows(rows)

		_, err := repo.ListByUser(t.Context(), "u1")
		if err == nil {
			t.Fatal("ListByUser() error = nil, want rows error")
		}
	})
}

func TestAvatarRepository_SetProcessed(t *testing.T) {
	thumbs := domain.ThumbnailKeys{"small": "k1"}

	t.Run("success", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsSetProcessedQuery)).
			WithArgs(100, 200, sqlmock.AnyArg(), domain.StatusSuccess, "a1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := repo.SetProcessed(t.Context(), "a1", 100, 200, thumbs); err != nil {
			t.Fatalf("SetProcessed() error = %v", err)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsSetProcessedQuery)).
			WithArgs(100, 200, sqlmock.AnyArg(), domain.StatusSuccess, "a1").
			WillReturnResult(sqlmock.NewResult(0, 0))

		if err := repo.SetProcessed(t.Context(), "a1", 100, 200, thumbs); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("SetProcessed() error = %v, want ErrNotFound", err)
		}
	})

	t.Run("exec_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsSetProcessedQuery)).
			WillReturnError(errors.New("boom"))

		if err := repo.SetProcessed(t.Context(), "a1", 100, 200, thumbs); err == nil {
			t.Fatal("SetProcessed() error = nil, want non-nil")
		}
	})

	t.Run("rows_affected_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsSetProcessedQuery)).
			WithArgs(100, 200, sqlmock.AnyArg(), domain.StatusSuccess, "a1").
			WillReturnResult(sqlmock.NewErrorResult(errors.New("rows boom")))

		if err := repo.SetProcessed(t.Context(), "a1", 100, 200, thumbs); err == nil {
			t.Fatal("SetProcessed() error = nil, want non-nil")
		}
	})
}

func TestAvatarRepository_SetStatus(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsSetStatusQuery)).
			WithArgs(domain.StatusFailed, "a1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := repo.SetStatus(t.Context(), "a1", domain.StatusFailed); err != nil {
			t.Fatalf("SetStatus() error = %v", err)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsSetStatusQuery)).
			WithArgs(domain.StatusFailed, "a1").
			WillReturnResult(sqlmock.NewResult(0, 0))

		if err := repo.SetStatus(t.Context(), "a1", domain.StatusFailed); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("SetStatus() error = %v, want ErrNotFound", err)
		}
	})

	t.Run("exec_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsSetStatusQuery)).
			WillReturnError(errors.New("boom"))

		if err := repo.SetStatus(t.Context(), "a1", domain.StatusFailed); err == nil {
			t.Fatal("SetStatus() error = nil, want non-nil")
		}
	})

	t.Run("rows_affected_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsSetStatusQuery)).
			WithArgs(domain.StatusFailed, "a1").
			WillReturnResult(sqlmock.NewErrorResult(errors.New("rows boom")))

		if err := repo.SetStatus(t.Context(), "a1", domain.StatusFailed); err == nil {
			t.Fatal("SetStatus() error = nil, want non-nil")
		}
	})
}

func TestAvatarRepository_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsDeleteQuery)).
			WithArgs("a1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := repo.Delete(t.Context(), "a1"); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsDeleteQuery)).
			WithArgs("a1").
			WillReturnResult(sqlmock.NewResult(0, 0))

		if err := repo.Delete(t.Context(), "a1"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Delete() error = %v, want ErrNotFound", err)
		}
	})

	t.Run("exec_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsDeleteQuery)).
			WillReturnError(errors.New("boom"))

		if err := repo.Delete(t.Context(), "a1"); err == nil {
			t.Fatal("Delete() error = nil, want non-nil")
		}
	})

	t.Run("rows_affected_error", func(t *testing.T) {
		repo, mock := newAvatarRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(avatarsDeleteQuery)).
			WithArgs("a1").
			WillReturnResult(sqlmock.NewErrorResult(errors.New("rows boom")))

		if err := repo.Delete(t.Context(), "a1"); err == nil {
			t.Fatal("Delete() error = nil, want non-nil")
		}
	})
}
