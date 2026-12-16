package tmux

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// commandTimeout bounds every tmux invocation so a slow or wedged tmux server
// can never stall the caller.
const commandTimeout = 500 * time.Millisecond

// Adapter interacts with the Tmux window environment.
type Adapter struct {
	windowID     string
	originalName string
	isActive     bool

	mu       sync.Mutex
	lastName string
	stopped  bool
}

// New returns a new Tmux adapter initialized with the current window ID and original name.
func New() *Adapter {
	a := &Adapter{
		isActive: os.Getenv("TMUX") != "",
	}
	if a.isActive {
		if id, err := run("display-message", "-p", "#{window_id}"); err == nil {
			a.windowID = id
			if name, err := run("display-message", "-t", id, "-p", "#W"); err == nil {
				a.originalName = name
				a.lastName = name
			}
		}
	}
	return a
}

// IsActive reports whether the current process is running inside a Tmux session.
func (a *Adapter) IsActive() bool {
	return a != nil && a.isActive && a.windowID != ""
}

// WindowID returns the queried window ID.
func (a *Adapter) WindowID() string {
	return a.windowID
}

// OriginalName returns the original window name retrieved at initialization.
func (a *Adapter) OriginalName() string {
	return a.originalName
}

// RenameWindow sets the targeted Tmux window name. Repeated calls with the
// same name are skipped to avoid spawning a tmux process every tick. Safe to
// call from multiple goroutines.
func (a *Adapter) RenameWindow(name string) error {
	if !a.IsActive() {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped {
		return nil
	}
	return a.renameLocked(name)
}

// Restore resets the window name to the one captured at initialization and
// stops the adapter, so renames still in flight cannot overwrite it.
func (a *Adapter) Restore() error {
	if !a.IsActive() {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped {
		return nil
	}
	a.stopped = true
	if a.originalName == "" {
		return nil
	}
	return a.renameLocked(a.originalName)
}

func (a *Adapter) renameLocked(name string) error {
	if name == a.lastName {
		return nil
	}
	if _, err := run("rename-window", "-t", a.windowID, name); err != nil {
		return err
	}
	a.lastName = name
	return nil
}

func run(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "tmux", args...).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
