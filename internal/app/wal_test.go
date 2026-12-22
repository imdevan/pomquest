package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func walSize(t *testing.T, dbPath string) int64 {
	t.Helper()
	st, err := os.Stat(dbPath + "-wal")
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return st.Size()
}

func writeQuests(t *testing.T, dbPath string, n int) {
	t.Helper()
	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	for i := range n {
		if err := db.Create(&Quest{Title: fmt.Sprintf("quest %d", i)}).Error; err != nil {
			t.Fatal(err)
		}
	}
}

func TestInitDB_TruncatesLeftoverWAL(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "wal.db")
	writeQuests(t, dbPath, 200)
	if walSize(t, dbPath) == 0 {
		t.Fatal("expected writes to leave a WAL")
	}

	// A second open, as after a crash that left the WAL behind.
	db, err := initDBUncached(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		_ = CloseDB(dbPath)
	})
	if got := walSize(t, dbPath); got != 0 {
		t.Fatalf("expected WAL truncated on open, got %d bytes", got)
	}
}

func TestCloseDB_RemovesWAL(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "wal.db")
	writeQuests(t, dbPath, 200)
	if err := CloseDB(dbPath); err != nil {
		t.Fatal(err)
	}
	if got := walSize(t, dbPath); got != 0 {
		t.Fatalf("expected WAL removed on close, got %d bytes", got)
	}
}
