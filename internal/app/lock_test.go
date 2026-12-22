package app

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// 6.9 a second acquire fails while the first is held; a dead holder's lock is reclaimed.
func TestInstanceLock_SecondAcquireFails(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "pomquest.db")

	first, err := AcquireInstanceLock(dbPath)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}

	_, err = AcquireInstanceLock(dbPath)
	var running *AlreadyRunningError
	if !errors.As(err, &running) {
		t.Fatalf("second acquire: want AlreadyRunningError, got %v", err)
	}
	if running.PID != os.Getpid() {
		t.Fatalf("pid = %d, want %d", running.PID, os.Getpid())
	}
	if want := "pomquest is already running (pid " + strconv.Itoa(os.Getpid()) + ")"; err.Error() != want {
		t.Fatalf("message = %q, want %q", err.Error(), want)
	}

	if err := first.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}
	again, err := AcquireInstanceLock(dbPath)
	if err != nil {
		t.Fatalf("acquire after release: %v", err)
	}
	_ = again.Release()
}

func TestInstanceLock_ReclaimsStaleLock(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "pomquest.db")
	lockPath := LockPathForDB(dbPath)

	// A PID far above any real pid_max: no such process.
	if err := os.WriteFile(lockPath, []byte("999999999"), 0o644); err != nil {
		t.Fatalf("write stale lock: %v", err)
	}
	lock, err := AcquireInstanceLock(dbPath)
	if err != nil {
		t.Fatalf("acquire over stale lock: %v", err)
	}
	defer func() { _ = lock.Release() }()

	data, _ := os.ReadFile(lockPath)
	if string(data) != strconv.Itoa(os.Getpid()) {
		t.Fatalf("lock pid = %q, want %d", data, os.Getpid())
	}
}

func TestInstanceLock_InMemorySkipped(t *testing.T) {
	lock, err := AcquireInstanceLock(":memory:")
	if err != nil || lock != nil {
		t.Fatalf("in-memory: lock=%v err=%v", lock, err)
	}
}
