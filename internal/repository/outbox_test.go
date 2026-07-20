package repository

import (
	"errors"
	"regexp"
	"testing"

	"gophprofile/internal/shared/db/conn"

	"github.com/DATA-DOG/go-sqlmock"
)

func newOutboxRepo(t *testing.T) (*OutboxRepository, sqlmock.Sqlmock) {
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
	return NewOutboxRepository(&conn.DB{DB: db}), mock
}

func TestOutboxRepository_Add(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newOutboxRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(outboxAddQuery)).
			WithArgs("avatars", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.Add(t.Context(), "avatars", map[string]string{"id": "1"}); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	})

	t.Run("marshal_error", func(t *testing.T) {
		repo, _ := newOutboxRepo(t)
		if err := repo.Add(t.Context(), "avatars", make(chan int)); err == nil {
			t.Fatal("Add() error = nil, want marshal error")
		}
	})

	t.Run("exec_error", func(t *testing.T) {
		repo, mock := newOutboxRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(outboxAddQuery)).
			WithArgs("avatars", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnError(errors.New("boom"))

		if err := repo.Add(t.Context(), "avatars", map[string]string{"id": "1"}); err == nil {
			t.Fatal("Add() error = nil, want non-nil")
		}
	})
}

func TestOutboxRepository_FetchUnpublished(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newOutboxRepo(t)
		rows := sqlmock.NewRows([]string{"id", "queue", "payload", "headers"}).
			AddRow("1", "avatars", []byte(`{"id":"1"}`), []byte(`{}`)).
			AddRow("2", "avatars", []byte(`{"id":"2"}`), []byte(`{}`))
		mock.ExpectQuery(regexp.QuoteMeta(outboxFetchUnpublishedQuery)).
			WithArgs(10).
			WillReturnRows(rows)

		got, err := repo.FetchUnpublished(t.Context(), 10)
		if err != nil {
			t.Fatalf("FetchUnpublished() error = %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("FetchUnpublished() len = %d, want 2", len(got))
		}
		if got[0].ID != "1" || got[0].Queue != "avatars" || string(got[0].Payload) != `{"id":"1"}` {
			t.Fatalf("FetchUnpublished() row = %+v, unexpected", got[0])
		}
	})

	t.Run("query_error", func(t *testing.T) {
		repo, mock := newOutboxRepo(t)
		mock.ExpectQuery(regexp.QuoteMeta(outboxFetchUnpublishedQuery)).
			WithArgs(10).
			WillReturnError(errors.New("boom"))

		if _, err := repo.FetchUnpublished(t.Context(), 10); err == nil {
			t.Fatal("FetchUnpublished() error = nil, want non-nil")
		}
	})

	t.Run("scan_error", func(t *testing.T) {
		repo, mock := newOutboxRepo(t)
		rows := sqlmock.NewRows([]string{"id", "queue"}).AddRow("1", "avatars")
		mock.ExpectQuery(regexp.QuoteMeta(outboxFetchUnpublishedQuery)).
			WithArgs(10).
			WillReturnRows(rows)

		if _, err := repo.FetchUnpublished(t.Context(), 10); err == nil {
			t.Fatal("FetchUnpublished() error = nil, want scan error")
		}
	})

	t.Run("rows_error", func(t *testing.T) {
		repo, mock := newOutboxRepo(t)
		rows := sqlmock.NewRows([]string{"id", "queue", "payload", "headers"}).
			AddRow("1", "avatars", []byte(`{}`), []byte(`{}`)).
			RowError(0, errors.New("row boom"))
		mock.ExpectQuery(regexp.QuoteMeta(outboxFetchUnpublishedQuery)).
			WithArgs(10).
			WillReturnRows(rows)

		if _, err := repo.FetchUnpublished(t.Context(), 10); err == nil {
			t.Fatal("FetchUnpublished() error = nil, want rows error")
		}
	})
}

func TestOutboxRepository_MarkPublished(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newOutboxRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(outboxMarkPublishedQuery)).
			WithArgs("1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := repo.MarkPublished(t.Context(), "1"); err != nil {
			t.Fatalf("MarkPublished() error = %v", err)
		}
	})

	t.Run("exec_error", func(t *testing.T) {
		repo, mock := newOutboxRepo(t)
		mock.ExpectExec(regexp.QuoteMeta(outboxMarkPublishedQuery)).
			WithArgs("1").
			WillReturnError(errors.New("boom"))

		if err := repo.MarkPublished(t.Context(), "1"); err == nil {
			t.Fatal("MarkPublished() error = nil, want non-nil")
		}
	})
}
