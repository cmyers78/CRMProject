package database

import (
	"path/filepath"
	"testing"
)

func TestInitDB(t *testing.T) {
	db, err := InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	if err := CloseDB(db); err != nil {
		t.Errorf("CloseDB: %v", err)
	}
}

func TestInitDB_BadPath(t *testing.T) {
	// The directory does not exist, so SQLite cannot create the file.
	bad := filepath.Join(t.TempDir(), "missing-dir", "crm.db")

	db, err := InitDB(bad)
	if err == nil {
		_ = CloseDB(db)
		t.Fatal("expected an error for an unreachable database path, got nil")
	}
}

func TestCreateTables_IsIdempotent(t *testing.T) {
	db := newTestDB(t) // already ran CreateTables once

	// Server start-up calls CreateTables every time, so running it again
	// against an existing table must not fail.
	if err := CreateTables(db); err != nil {
		t.Errorf("second CreateTables: %v", err)
	}
}

func TestCreateTables_Error(t *testing.T) {
	db := newTestDB(t)
	_ = db.Close()

	if err := CreateTables(db); err == nil {
		t.Fatal("expected an error from a closed database, got nil")
	}
}

func TestCloseDB_Nil(t *testing.T) {
	if err := CloseDB(nil); err != nil {
		t.Errorf("CloseDB(nil) = %v, want nil", err)
	}
}
