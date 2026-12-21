// Package help provides the shared keybinding help used by every screen.
//
// Screens show a single "?: help" hint in their footer. Pressing "?" opens a
// centered, boxed popup listing every keybinding for that screen; "?", "esc"
// or "q" closes it. While the popup is open it swallows all other keys so the
// screen underneath does not react.
package help

import (
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/pomquest/internal/ui"
)

// ToggleKey opens and closes the help popup.
var ToggleKey = key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "toggle help"))

// closeKeys close the popup when it is visible (in addition to ToggleKey).
var closeKeys = []string{"?", "esc", "q"}

// Model holds the help popup state for one screen.
type Model struct {
	Theme   ui.Theme
	Title   string
	Keys    []key.Binding
	Visible bool
}

// New builds a help model with the given title and keybindings.
func New(theme ui.Theme, title string, keys ...key.Binding) Model {
	return Model{Theme: theme, Title: title, Keys: keys}
}

// WithKeys returns a copy with the keybindings replaced. Screens whose keys
// depend on state build them at render time and pass them through here.
func (m Model) WithKeys(keys ...key.Binding) Model {
	m.Keys = keys
	return m
}

// WithTheme returns a copy using the given theme.
func (m Model) WithTheme(theme ui.Theme) Model {
	m.Theme = theme
	return m
}

// Bind is shorthand for a display-only binding shown in the popup.
func Bind(keys, desc string) key.Binding {
	return key.NewBinding(key.WithKeys(keys), key.WithHelp(keys, desc))
}

// Toggle flips popup visibility.
func (m *Model) Toggle() { m.Visible = !m.Visible }

// Close hides the popup.
func (m *Model) Close() { m.Visible = false }

// Update handles help keys. It returns handled=true when the message was
// consumed by help and the screen should not process it further:
//   - "?" always toggles the popup;
//   - while visible, "esc"/"q" close it and every other key (and mouse
//     event) is swallowed, except ctrl+c which closes the popup and is passed
//     through so the screen can still quit.
func (m Model) Update(msg tea.Msg) (Model, bool) {
	if _, isMouse := msg.(tea.MouseMsg); isMouse {
		// The popup covers the screen: don't let clicks reach it.
		return m, m.Visible
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, false
	}
	s := k.String()
	if !m.Visible {
		if key.Matches(k, ToggleKey) {
			m.Visible = true
			return m, true
		}
		return m, false
	}
	if s == "ctrl+c" {
		m.Visible = false
		return m, false
	}
	if slices.Contains(closeKeys, s) {
		m.Visible = false
	}
	return m, true
}

// Hint renders the one-line footer hint ("?: help").
func (m Model) Hint() string {
	return lipgloss.NewStyle().
		Foreground(m.Theme.Muted).
		MarginTop(1).
		Render(ToggleKey.Help().Key + ": help")
}

// Popup renders the boxed list of keybindings (without positioning).
func (m Model) Popup() string {
	keyStyle := lipgloss.NewStyle().Foreground(m.Theme.Secondary).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(m.Theme.Text)
	mutedStyle := lipgloss.NewStyle().Foreground(m.Theme.Muted)
	titleStyle := lipgloss.NewStyle().Foreground(m.Theme.Headings).Bold(true)

	bindings := make([]key.Binding, 0, len(m.Keys)+1)
	for _, b := range m.Keys {
		if b.Help().Key == "" && b.Help().Desc == "" {
			continue
		}
		bindings = append(bindings, b)
	}

	keyW := 0
	for _, b := range bindings {
		if w := lipgloss.Width(b.Help().Key); w > keyW {
			keyW = w
		}
	}
	if w := lipgloss.Width(ToggleKey.Help().Key + "/esc"); w > keyW {
		keyW = w
	}

	var rows []string
	title := m.Title
	if title == "" {
		title = "Keybindings"
	}
	rows = append(rows, titleStyle.Render(title), "")
	for _, b := range bindings {
		h := b.Help()
		pad := strings.Repeat(" ", keyW-lipgloss.Width(h.Key))
		rows = append(rows, keyStyle.Render(h.Key)+pad+"  "+descStyle.Render(h.Desc))
	}
	closeKey := ToggleKey.Help().Key + "/esc"
	rows = append(rows, "", mutedStyle.Render(closeKey+strings.Repeat(" ", keyW-lipgloss.Width(closeKey))+"  close help"))

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.Theme.Primary).
		Padding(0, 2).
		Render(strings.Join(rows, "\n"))
}

// View returns base unchanged when the popup is hidden, otherwise base with
// the popup drawn centered on top. width/height give the area to center in;
// pass 0 to use base's own size.
func (m Model) View(base string, width, height int) string {
	if !m.Visible {
		return base
	}
	return Overlay(base, m.Popup(), width, height)
}

// Overlay draws fg centered over bg, preserving bg's content around it.
func Overlay(bg, fg string, width, height int) string {
	bgLines := strings.Split(bg, "\n")
	fgLines := strings.Split(fg, "\n")

	if width <= 0 {
		width = lipgloss.Width(bg)
	}
	if height <= 0 {
		height = len(bgLines)
	}
	fgW := lipgloss.Width(fg)
	fgH := len(fgLines)
	if width < fgW {
		width = fgW
	}
	if height < fgH {
		height = fgH
	}
	for len(bgLines) < height {
		bgLines = append(bgLines, "")
	}

	top := (height - fgH) / 2
	left := (width - fgW) / 2

	for i, fl := range fgLines {
		row := top + i
		bl := bgLines[row]
		blW := ansi.StringWidth(bl)

		leftPart := ansi.Truncate(bl, left, "")
		if lw := ansi.StringWidth(leftPart); lw < left {
			leftPart += strings.Repeat(" ", left-lw)
		}
		flW := ansi.StringWidth(fl)
		if flW < fgW {
			fl += strings.Repeat(" ", fgW-flW)
		}
		rightPart := ""
		if blW > left+fgW {
			rightPart = ansi.TruncateLeft(bl, left+fgW, "")
		}
		bgLines[row] = leftPart + "\x1b[0m" + fl + "\x1b[0m" + rightPart
	}
	return strings.Join(bgLines, "\n")
}
