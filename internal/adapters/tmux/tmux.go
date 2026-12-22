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
	autoRename   bool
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
			if auto, err := run("display-message", "-t", id, "-p", "#{automatic-rename}"); err == nil {
				a.autoRename = auto == "1"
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
// stops the adapter, so renames still in flight cannot overwrite it. If the
// window was auto-renaming before (tmux's default), automatic-rename is
// switched back on so tmux resumes naming it after the running program;
// rename-window turns it off.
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
	if a.lastName == a.originalName && !a.autoRename {
		return nil
	}
	if a.originalName != "" {
		if err := a.renameLocked(a.originalName); err != nil {
			return err
		}
	}
	if a.autoRename {
		if _, err := run("set-option", "-w", "-t", a.windowID, "automatic-rename", "on"); err != nil {
			return err
		}
	}
	return nil
}

// WindowFocused reports whether a tmux client whose terminal has focus is
// showing this adapter's window. tmux only tracks client focus when the
// focus-events option is on.
func (a *Adapter) WindowFocused() (bool, error) {
	if !a.IsActive() {
		return false, nil
	}
	out, err := run("list-clients", "-F", "#{client_flags}|#{window_id}")
	if err != nil {
		return false, err
	}
	return windowFocusedIn(out, a.windowID), nil
}

// windowFocusedIn parses list-clients output of "flags|window_id" lines.
func windowFocusedIn(out, windowID string) bool {
	for _, line := range strings.Split(out, "\n") {
		flags, win, ok := strings.Cut(strings.TrimSpace(line), "|")
		if !ok || win != windowID {
			continue
		}
		for _, f := range strings.Split(flags, ",") {
			if f == "focused" {
				return true
			}
		}
	}
	return false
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
