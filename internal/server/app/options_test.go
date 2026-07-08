package app

import (
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/deps"
	"io"
	"log/slog"
	"testing"
)

func TestWithDB(t *testing.T) {
	d := &appDeps{}
	if err := deps.Apply(d, WithDB(nil)); err == nil {
		t.Error("WithDB(nil) error = nil, want error")
	}

	db := &conn.DB{}
	d = &appDeps{}
	if err := deps.Apply(d, WithDB(db)); err != nil {
		t.Fatalf("WithDB(db) error = %v, want nil", err)
	}
	if d.db != db {
		t.Error("WithDB did not set db")
	}
}

func TestWithLogger(t *testing.T) {
	d := &appDeps{}
	if err := deps.Apply(d, WithLogger(nil)); err == nil {
		t.Error("WithLogger(nil) error = nil, want error")
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	d = &appDeps{}
	if err := deps.Apply(d, WithLogger(log)); err != nil {
		t.Fatalf("WithLogger(log) error = %v, want nil", err)
	}
	if d.log != log {
		t.Error("WithLogger did not set log")
	}
}

func TestWithConfig(t *testing.T) {
	d := &appDeps{}
	if err := deps.Apply(d, WithConfig()); err != nil {
		t.Fatalf("WithConfig() error = %v, want nil", err)
	}
	if d.cfg == nil {
		t.Error("WithConfig did not set cfg")
	}
}
