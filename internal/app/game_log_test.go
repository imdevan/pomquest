package app

import (
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func countGameLogRows(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var n int64
	if err := db.Raw("SELECT COUNT(*) FROM game_logs").Scan(&n).Error; err != nil {
		t.Fatalf("count game_logs: %v", err)
	}
	return n
}

func storedMessages(t *testing.T, db *gorm.DB, gameStateID uint) []string {
	t.Helper()
	msgs, err := LoadGameLogs(db, gameStateID)
	if err != nil {
		t.Fatalf("load logs: %v", err)
	}
	return msgs
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SyncGameLogs inserts new lines, updates edited ones, keeps unchanged rows
// as they are and hard deletes lines trimmed off the front.
func TestSyncGameLogs_WritesOnlyChanges(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "sync_logs.db")
	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = CloseDB(dbPath) })
	const gsID = 7

	msgs := []string{"enter", "room 1", ". "}
	saved, err := SyncGameLogs(db, gsID, nil, 0, msgs)
	if err != nil {
		t.Fatalf("first sync: %v", err)
	}
	if len(saved) != 3 || saved[0].ID == 0 || saved[2].ID == 0 {
		t.Fatalf("first sync rows: %+v", saved)
	}

	// Pacing dot edited in place and one new line appended.
	msgs = []string{"enter", "room 1", ". . ", "fight"}
	next, err := SyncGameLogs(db, gsID, saved, 0, msgs)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	for i := 0; i < 3; i++ {
		if next[i].ID != saved[i].ID {
			t.Fatalf("row %d was rewritten: id %d -> %d", i, saved[i].ID, next[i].ID)
		}
	}
	if got := storedMessages(t, db, gsID); !equalStrings(got, msgs) {
		t.Fatalf("stored after edit+append = %q, want %q", got, msgs)
	}

	// Two lines trimmed off the front, one more appended.
	msgs = []string{". . ", "fight", "win"}
	next, err = SyncGameLogs(db, gsID, next, 2, msgs)
	if err != nil {
		t.Fatalf("third sync: %v", err)
	}
	if got := storedMessages(t, db, gsID); !equalStrings(got, msgs) {
		t.Fatalf("stored after trim = %q, want %q", got, msgs)
	}
	if n := countGameLogRows(t, db); n != 3 {
		t.Fatalf("game_logs holds %d rows, want 3 (trimmed rows must be hard deleted)", n)
	}
	if len(next) != 3 || next[2].Message != "win" {
		t.Fatalf("returned rows: %+v", next)
	}
}

// SaveGameLogs and ClearGameLogs leave no hidden rows behind.
func TestGameLogs_HardDelete(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "hard_delete.db")
	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = CloseDB(dbPath) })

	for i := 0; i < 5; i++ {
		if err := SaveGameLogs(db, 1, []string{"a", "b"}); err != nil {
			t.Fatalf("save: %v", err)
		}
	}
	if n := countGameLogRows(t, db); n != 2 {
		t.Fatalf("after repeated saves game_logs holds %d rows, want 2", n)
	}
	if err := ClearGameLogs(db, 1); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if n := countGameLogRows(t, db); n != 0 {
		t.Fatalf("after clear game_logs holds %d rows, want 0", n)
	}
}

// A database from the soft-delete era is cleaned up on open: hidden rows are
// removed, the deleted_at/updated_at columns dropped and live rows kept.
func TestInitDB_PurgesSoftDeletedGameLogs(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	for _, sql := range []string{
		"CREATE TABLE `game_logs` (`id` integer PRIMARY KEY AUTOINCREMENT,`created_at` datetime,`updated_at` datetime,`deleted_at` datetime,`game_state_id` integer,`message` text NOT NULL,`category` text DEFAULT \"general\",`timestamp` datetime)",
		"CREATE INDEX `idx_game_logs_game_state_id` ON `game_logs`(`game_state_id`)",
		"CREATE INDEX `idx_game_logs_deleted_at` ON `game_logs`(`deleted_at`)",
		"INSERT INTO game_logs (game_state_id, message, deleted_at) VALUES (1, 'old 1', CURRENT_TIMESTAMP), (1, 'old 2', CURRENT_TIMESTAMP)",
		"INSERT INTO game_logs (game_state_id, message) VALUES (1, 'live 1'), (1, 'live 2')",
	} {
		if err := legacy.Exec(sql).Error; err != nil {
			t.Fatalf("legacy setup %q: %v", sql, err)
		}
	}
	if sqlDB, err := legacy.DB(); err == nil {
		_ = sqlDB.Close()
	}

	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = CloseDB(dbPath) })

	if db.Migrator().HasColumn(&GameLog{}, "deleted_at") || db.Migrator().HasColumn(&GameLog{}, "updated_at") {
		t.Fatalf("legacy columns still present")
	}
	if n := countGameLogRows(t, db); n != 2 {
		t.Fatalf("game_logs holds %d rows, want the 2 live ones", n)
	}
	if got := storedMessages(t, db, 1); !equalStrings(got, []string{"live 1", "live 2"}) {
		t.Fatalf("live rows = %q", got)
	}
}
