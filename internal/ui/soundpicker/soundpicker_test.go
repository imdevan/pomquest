package soundpicker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/ui"
)

// newPicker browses a folder holding: empty/ sounds/(a.mp3) bell.WAV notes.txt
func newPicker(t *testing.T) (Model, string) {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"empty", "sounds"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"sounds/a.mp3", "bell.WAV", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return New(ui.ThemeFromConfig(domain.DefaultConfig()), "Quest alarm", filepath.Join(root, "bell.WAV")), root
}

func press(m Model, keys ...string) (Model, Action) {
	var action Action
	for _, k := range keys {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		}
		m, action = m.Update(msg)
	}
	return m, action
}

func TestSelect(t *testing.T) {
	for name, tc := range map[string]struct {
		keys   []string
		action Action
		path   string
	}{
		"file":              {[]string{"j", "j", "enter"}, ActionSelect, "bell.WAV"},
		"folder":            {[]string{"j", "enter"}, ActionSelect, "sounds"},
		"file in folder":    {[]string{"j", "l", "enter"}, ActionSelect, "sounds/a.mp3"},
		"shown folder":      {[]string{"j", "l", "."}, ActionSelect, "sounds"},
		"not audio":         {[]string{"j", "j", "j", "enter"}, ActionNone, ""},
		"folder, no audio":  {[]string{"enter"}, ActionNone, ""},
		"clear":             {[]string{"x"}, ActionClear, ""},
		"cancel":            {[]string{"esc"}, ActionCancel, ""},
		"into and back out": {[]string{"j", "l", "h", "j", "enter"}, ActionSelect, "bell.WAV"},
	} {
		t.Run(name, func(t *testing.T) {
			m, root := newPicker(t)
			m, action := press(m, tc.keys...)
			if action != tc.action {
				t.Fatalf("action = %v, want %v", action, tc.action)
			}
			want := ""
			if tc.path != "" {
				want = filepath.Join(root, tc.path)
			}
			if m.Path != want {
				t.Fatalf("path = %q, want %q", m.Path, want)
			}
			if tc.action == ActionNone && m.notice == "" {
				t.Fatal("expected a notice explaining the refusal")
			}
		})
	}
}

func TestUnreadableFolderStaysPut(t *testing.T) {
	m, root := newPicker(t)
	locked := filepath.Join(root, "empty")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if _, err := os.ReadDir(locked); err == nil {
		t.Skip("running as a user that ignores permissions")
	}
	m, action := press(m, "enter")
	if action != ActionNone || m.Directory() != root || m.notice == "" {
		t.Fatalf("action %v, dir %q, notice %q", action, m.Directory(), m.notice)
	}
	if m, action = press(m, "j", "enter"); action != ActionSelect || m.Path != filepath.Join(root, "sounds") {
		t.Fatalf("browsing should still work, got %v %q", action, m.Path)
	}
}

func TestStartsInExistingFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	theme := ui.ThemeFromConfig(domain.DefaultConfig())
	if got := New(theme, "", "").Directory(); got != home {
		t.Fatalf("expected home, got %q", got)
	}
	music := filepath.Join(home, "Music")
	if err := os.Mkdir(music, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := New(theme, "", "/no/such/alarm.mp3").Directory(); got != music {
		t.Fatalf("expected ~/Music, got %q", got)
	}
}

func TestViewFits(t *testing.T) {
	m, root := newPicker(t)
	for i := range 40 {
		name := strings.Repeat("long", 30) + string(rune('A'+i)) + ".mp3"
		if err := os.WriteFile(filepath.Join(root, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m = New(m.theme, "Quest alarm", filepath.Join(root, "bell.WAV"))
	m.SetSize(60, 20)
	m, _ = press(m, "G")
	view := m.View()
	if w := lipgloss.Width(view); w > 56 {
		t.Fatalf("width %d does not fit", w)
	}
	if h := lipgloss.Height(view); h > 16 {
		t.Fatalf("height %d does not fit:\n%s", h, view)
	}
}
