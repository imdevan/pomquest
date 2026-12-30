// Package soundpicker lets the user choose an audio file, or a folder of audio
// files, on top of the Bubbles filepicker.
package soundpicker

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/filepicker"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/pomquest/internal/adapters/alarm"
	"github.com/pomquest/internal/ui"
	"github.com/pomquest/internal/ui/help"
)

// Action is the outcome of a key press.
type Action int

const (
	// ActionNone means the user is still browsing.
	ActionNone Action = iota
	// ActionSelect means Path holds the chosen file or folder.
	ActionSelect
	// ActionClear means the user wants no sound file (the terminal bell).
	ActionClear
	// ActionCancel means the user left without choosing.
	ActionCancel
)

const (
	minRows  = 3
	maxRows  = 16
	maxWidth = 64
)

// Model is the sound picker.
type Model struct {
	// Path is the chosen file or folder after ActionSelect.
	Path string

	theme  ui.Theme
	title  string
	picker filepicker.Model
	notice string
	width  int
}

// New opens a picker near the current setting: in its folder if it still
// exists, else in ~/Music, else in the home folder.
func New(theme ui.Theme, title, current string) Model {
	fp := filepicker.New()
	fp.CurrentDirectory = startDir(current)
	fp.DirAllowed = true
	fp.FileAllowed = true
	fp.ShowPermissions = false
	fp.ShowSize = false
	fp.AutoHeight = false
	// AllowedTypes only dims other files here; choose does the real check.
	for _, ext := range alarm.Extensions() {
		fp.AllowedTypes = append(fp.AllowedTypes, ext, strings.ToUpper(ext))
	}
	// esc cancels the picker rather than going up a folder.
	fp.KeyMap.Back = key.NewBinding(key.WithKeys("h", "left", "backspace"))
	fp.Styles.Cursor = lipgloss.NewStyle().Foreground(theme.TextHighlight)
	fp.Styles.Selected = lipgloss.NewStyle().Foreground(theme.TextHighlight).Bold(true)
	fp.Styles.Directory = lipgloss.NewStyle().Foreground(theme.Primary)
	fp.Styles.File = lipgloss.NewStyle().Foreground(theme.Text)
	fp.Styles.DisabledFile = lipgloss.NewStyle().Foreground(theme.Muted)
	fp.Styles.DisabledCursor = lipgloss.NewStyle().Foreground(theme.Muted)
	fp.Styles.DisabledSelected = lipgloss.NewStyle().Foreground(theme.Muted)
	fp.Styles.EmptyDirectory = lipgloss.NewStyle().Foreground(theme.Muted).PaddingLeft(2).SetString("(empty folder)")

	m := Model{theme: theme, title: title, picker: fp, width: maxWidth}
	m.picker.SetHeight(maxRows)
	m.run(m.picker.Init())
	return m
}

// SetSize fits the picker into the given terminal size.
func (m *Model) SetSize(width, height int) {
	m.width = max(min(maxWidth, width-4), 10)
	rows := max(min(maxRows, height-12), minRows)
	if rows == m.picker.Height {
		return
	}
	m.picker.SetHeight(rows)
	// Rebuild the visible range, which SetHeight leaves out of step.
	m.send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
}

// Directory returns the folder being browsed.
func (m Model) Directory() string { return m.picker.CurrentDirectory }

// Update handles a key press and reports what the user decided.
func (m Model) Update(msg tea.KeyMsg) (Model, Action) {
	m.notice = ""
	switch msg.String() {
	case "esc", "q", "ctrl+c":
		return m, ActionCancel
	case "x":
		return m, ActionClear
	case ".":
		return m.choose(m.picker.CurrentDirectory)
	}

	m.picker.Path = ""
	if !m.send(msg) {
		return m, ActionNone
	}
	if m.picker.Path != "" {
		return m.choose(m.picker.Path)
	}
	return m, ActionNone
}

// choose accepts path if it is an audio file or a folder containing some.
func (m Model) choose(path string) (Model, Action) {
	info, err := os.Stat(path)
	switch {
	case err != nil:
		m.notice = fmt.Sprintf("Can't open %s", filepath.Base(path))
	case info.IsDir() && len(alarm.AudioFiles(path)) == 0:
		m.notice = fmt.Sprintf("No audio files directly in %s", filepath.Base(path))
	case !info.IsDir() && !alarm.IsAudioFile(path):
		m.notice = fmt.Sprintf("%s is not a supported audio file", filepath.Base(path))
	default:
		m.Path = path
		return m, ActionSelect
	}
	return m, ActionNone
}

// send passes a key to the filepicker. It returns false, staying in the
// previous folder, if the key led to a folder that can't be read.
func (m *Model) send(msg tea.KeyMsg) bool {
	before := m.picker.CurrentDirectory
	var cmd tea.Cmd
	m.picker, cmd = m.picker.Update(msg)

	dir := m.picker.CurrentDirectory
	if dir != before {
		if _, err := os.ReadDir(dir); err != nil {
			m.notice = fmt.Sprintf("Can't open %s", filepath.Base(dir))
			// Going back also restores the cursor the filepicker saved.
			m.picker, cmd = m.picker.Update(tea.KeyMsg{Type: tea.KeyLeft})
			m.run(cmd)
			return false
		}
	}
	m.run(cmd)
	return true
}

// run executes a filepicker command right away. Its only commands list a
// folder, and doing that inline means keys never act on a stale listing.
func (m *Model) run(cmd tea.Cmd) {
	if cmd != nil {
		m.picker, _ = m.picker.Update(cmd())
	}
}

// HelpKeys lists the picker's keybindings for the help popup.
func (m Model) HelpKeys() []key.Binding {
	return []key.Binding{
		help.Bind("↑/↓ k/j", "navigate"),
		help.Bind("→/l", "open folder"),
		help.Bind("←/h", "parent folder"),
		help.Bind("enter", "use file or folder"),
		help.Bind(".", "use the folder being shown"),
		help.Bind("x", "use the terminal bell"),
		help.Bind("q/esc", "cancel"),
	}
}

// View renders the picker.
func (m Model) View() string {
	title := lipgloss.NewStyle().Foreground(m.theme.Headings).Bold(true)
	muted := lipgloss.NewStyle().Foreground(m.theme.Muted)
	notice := lipgloss.NewStyle().Foreground(m.theme.TextHighlight)

	lines := []string{
		title.Render(m.title),
		muted.Render(ansi.TruncateLeft(m.Directory(), max(0, lipgloss.Width(m.Directory())-m.width+1), "…")),
		"",
	}
	lines = append(lines, strings.Split(strings.TrimRight(m.picker.View(), "\n"), "\n")...)
	for len(lines) < m.picker.Height+3 {
		lines = append(lines, "")
	}
	lines = append(lines, "",
		notice.Render(m.notice),
		muted.Render("enter: use • →: open • .: this folder • x: bell • esc: cancel"),
	)
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, m.width, "…")
	}
	return lipgloss.NewStyle().Width(m.width).Render(strings.Join(lines, "\n"))
}

func startDir(current string) string {
	home, _ := os.UserHomeDir()
	candidates := []string{}
	if path := alarm.ExpandPath(current); path != "" {
		// For a folder, start in its parent so it can be reselected or changed.
		candidates = append(candidates, filepath.Dir(path))
	}
	candidates = append(candidates, filepath.Join(home, "Music"), home)
	for _, dir := range candidates {
		if _, err := os.ReadDir(dir); err == nil {
			return dir
		}
	}
	return string(filepath.Separator)
}
