package alarm

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// playerCmd is an external program able to play a sound file.
type playerCmd struct {
	args []string
	// wavOnly marks players that play any other format as noise.
	wavOnly bool
}

// players are tried in order until one plays the file successfully.
var players = []playerCmd{
	{args: []string{"mpv", "--no-terminal", "--no-video"}},
	{args: []string{"ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet"}},
	{args: []string{"paplay"}},
	{args: []string{"afplay"}},
	{args: []string{"play", "-q"}},
	{args: []string{"aplay", "-q"}, wavOnly: true},
}

// beepCount and beepInterval control the terminal bell fallback.
const (
	beepCount    = 5
	beepInterval = 300 * time.Millisecond
)

// Player is a handle to a running alarm. A nil *Player is valid: Stop does
// nothing and Done is already closed.
type Player struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	stopped bool
	stop    chan struct{}
	done    chan struct{}
}

// Start plays the sound for an alarm setting (see Resolve) in the background
// and returns immediately. It rings the terminal bell if there is no sound or
// nothing can play it.
func Start(setting string) *Player {
	return start(setting, openBell)
}

func start(setting string, openBell func() (io.Writer, func())) *Player {
	p := &Player{stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(p.done)
		if sound := Resolve(setting); sound != "" && p.playFile(sound) {
			return
		}
		w, closeBell := openBell()
		defer closeBell()
		p.beep(w)
	}()
	return p
}

// Stop silences the alarm. It is safe to call multiple times.
func (p *Player) Stop() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stopped {
		return
	}
	p.stopped = true
	close(p.stop)
	if p.cmd != nil {
		_ = p.cmd.Process.Kill()
	}
}

// Done returns a channel closed once the alarm has finished or was stopped.
func (p *Player) Done() <-chan struct{} {
	if p == nil {
		c := make(chan struct{})
		close(c)
		return c
	}
	return p.done
}

// playFile blocks until sound has played or the alarm is stopped. It returns
// false if no player could play it.
func (p *Player) playFile(sound string) bool {
	isWav := strings.EqualFold(filepath.Ext(sound), ".wav")
	for _, pl := range players {
		if pl.wavOnly && !isWav {
			continue
		}
		args := append(append([]string{}, pl.args[1:]...), sound)
		cmd := exec.Command(pl.args[0], args...)

		p.mu.Lock()
		if p.stopped {
			p.mu.Unlock()
			return true
		}
		if err := cmd.Start(); err != nil {
			p.mu.Unlock()
			continue
		}
		p.cmd = cmd
		p.mu.Unlock()

		err := cmd.Wait()

		p.mu.Lock()
		p.cmd = nil
		stopped := p.stopped
		p.mu.Unlock()
		if err == nil || stopped {
			return true
		}
	}
	return false
}

func (p *Player) beep(w io.Writer) {
	for range beepCount {
		select {
		case <-p.stop:
			return
		default:
		}
		_, _ = w.Write([]byte("\a"))
		select {
		case <-p.stop:
			return
		case <-time.After(beepInterval):
		}
	}
}

// openBell prefers the controlling terminal so the bell does not interleave
// with Bubble Tea's stdout rendering.
func openBell() (io.Writer, func()) {
	if tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0); err == nil {
		return tty, func() { _ = tty.Close() }
	}
	return os.Stdout, func() {}
}
