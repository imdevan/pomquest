package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// LockFileName is the single-instance lock created next to the database.
const LockFileName = "pomquest.lock"

// AlreadyRunningError reports that another live pomquest process holds the lock.
type AlreadyRunningError struct {
	PID int
}

func (e *AlreadyRunningError) Error() string {
	return fmt.Sprintf("pomquest is already running (pid %d)", e.PID)
}

// InstanceLock is a held single-instance lock. Release it on exit.
type InstanceLock struct {
	path string
	pid  int
}

// LockPathForDB returns the lock file path that sits next to dbPath.
func LockPathForDB(dbPath string) string {
	return filepath.Join(filepath.Dir(dbPath), LockFileName)
}

// AcquireInstanceLock takes the lock file next to dbPath, writing this process's PID.
// If a live process already holds it, an *AlreadyRunningError is returned.
// A lock left by a dead process (or an unreadable lock) is reclaimed.
// In-memory databases need no lock: a nil lock and nil error are returned.
func AcquireInstanceLock(dbPath string) (*InstanceLock, error) {
	if dbPath == "" || dbPath == ":memory:" || strings.HasPrefix(dbPath, "file::memory:") {
		return nil, nil
	}
	path := LockPathForDB(dbPath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create lock directory: %w", err)
	}

	pid := os.Getpid()
	for attempt := 0; attempt < 2; attempt++ {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			_, werr := f.WriteString(strconv.Itoa(pid))
			cerr := f.Close()
			if werr != nil || cerr != nil {
				_ = os.Remove(path)
				return nil, fmt.Errorf("failed to write lock file: %w", errors.Join(werr, cerr))
			}
			return &InstanceLock{path: path, pid: pid}, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("failed to create lock file: %w", err)
		}

		if holder, ok := readLockPID(path); ok && processAlive(holder) {
			return nil, &AlreadyRunningError{PID: holder}
		}
		// Stale lock: the holder is gone. Remove it and try once more.
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("failed to remove stale lock file: %w", err)
		}
	}
	if holder, ok := readLockPID(path); ok {
		return nil, &AlreadyRunningError{PID: holder}
	}
	return nil, errors.New("failed to acquire lock file")
}

// Release removes the lock file if this lock still owns it. Safe on a nil lock.
func (l *InstanceLock) Release() error {
	if l == nil {
		return nil
	}
	if holder, ok := readLockPID(l.path); ok && holder != l.pid {
		return nil
	}
	if err := os.Remove(l.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func readLockPID(path string) (int, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return 0, false
	}
	return pid, true
}
