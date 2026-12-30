package alarm

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// usePlayers replaces the external players for one test.
func usePlayers(t *testing.T, cmds ...playerCmd) {
	t.Helper()
	old := players
	players = cmds
	t.Cleanup(func() { players = old })
}

func waitDone(t *testing.T, p *Player) {
	t.Helper()
	select {
	case <-p.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("alarm did not finish")
	}
}

func bufferBell(buf *bytes.Buffer) func() (io.Writer, func()) {
	return func() (io.Writer, func()) { return buf, func() {} }
}

func TestResolve(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, "a, $b.mp3", "notes.txt")
	empty := t.TempDir()
	file := filepath.Join(dir, "a, $b.mp3")

	for name, tc := range map[string]struct{ in, want string }{
		"empty":           {"  ", ""},
		"file":            {file, file},
		"folder":          {dir, file},
		"missing":         {filepath.Join(dir, "nope.mp3"), ""},
		"folder no audio": {empty, ""},
	} {
		if got := Resolve(tc.in); got != tc.want {
			t.Errorf("%s: Resolve(%q) = %q, want %q", name, tc.in, got, tc.want)
		}
	}
}

func TestResolveFolderPicksRandomAudioOnly(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, "a.mp3", "b.WAV", "cover.jpg")
	if err := os.Mkdir(filepath.Join(dir, "sub.mp3"), 0o755); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for range 200 {
		seen[filepath.Base(Resolve(dir))] = true
	}
	if !seen["a.mp3"] || !seen["b.WAV"] || len(seen) != 2 {
		t.Fatalf("expected both audio files and nothing else, got %v", seen)
	}
}

func TestResolveExpandsHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeFiles(t, home, "alarm.mp3")
	if got, want := Resolve("~/alarm.mp3"), filepath.Join(home, "alarm.mp3"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestStartWithoutSoundRingsBell(t *testing.T) {
	var buf bytes.Buffer
	p := start("", bufferBell(&buf))
	waitDone(t, p)
	if got := strings.Count(buf.String(), "\a"); got != beepCount {
		t.Fatalf("expected %d bells, got %d", beepCount, got)
	}
}

func TestStartFallsThroughFailingPlayers(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, "a.mp3")
	out := filepath.Join(dir, "played")
	usePlayers(t,
		playerCmd{args: []string{"pomquest-no-such-player"}},
		playerCmd{args: []string{"false"}},
		playerCmd{args: []string{"touch", filepath.Join(dir, "noise")}, wavOnly: true},
		playerCmd{args: []string{"touch", out}},
	)
	var buf bytes.Buffer
	waitDone(t, start(filepath.Join(dir, "a.mp3"), bufferBell(&buf)))

	if _, err := os.Stat(out); err != nil {
		t.Fatal("expected the working player to be used")
	}
	if _, err := os.Stat(filepath.Join(dir, "noise")); err == nil {
		t.Fatal("wav-only player must not get an mp3")
	}
	if buf.Len() != 0 {
		t.Fatal("expected no bell when a player worked")
	}
}

func TestStartRingsBellWhenNoPlayerWorks(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, "a.mp3")
	usePlayers(t, playerCmd{args: []string{"false"}})
	var buf bytes.Buffer
	waitDone(t, start(filepath.Join(dir, "a.mp3"), bufferBell(&buf)))
	if buf.Len() == 0 {
		t.Fatal("expected the bell fallback")
	}
}

func TestStopKillsPlayer(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, "a.mp3")
	usePlayers(t, playerCmd{args: []string{"sh", "-c", "exec sleep 60"}})
	var buf bytes.Buffer
	p := start(filepath.Join(dir, "a.mp3"), bufferBell(&buf))
	time.Sleep(50 * time.Millisecond)
	p.Stop()
	p.Stop() // idempotent
	waitDone(t, p)
	if buf.Len() != 0 {
		t.Fatal("a stopped alarm must not fall back to the bell")
	}
}

func TestStopInterruptsBell(t *testing.T) {
	var buf bytes.Buffer
	p := start("", bufferBell(&buf))
	p.Stop()
	waitDone(t, p)
	if got := buf.Len(); got >= beepCount {
		t.Fatalf("expected stop to cut the bell short, got %d", got)
	}
}

func TestNilPlayerIsSafe(t *testing.T) {
	var p *Player
	p.Stop()
	waitDone(t, p)
}
