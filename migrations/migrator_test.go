package migrations

import "testing"

func TestMigrate_EmptyDSN(t *testing.T) {
	if err := Migrate(""); err == nil {
		t.Fatal("expected error for empty DSN")
	}
}

func TestMigrate_Unreachable(t *testing.T) {
	if err := Migrate("postgres://u:p@127.0.0.1:1/db?sslmode=disable"); err == nil {
		t.Fatal("expected error for unreachable database")
	}
}
