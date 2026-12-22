// Package pause provides a pause menu popup, drawn over a screen the same way
// as the help popup.
//
// While open it swallows every key and mouse event (except ctrl+c, which is
// passed through so the screen can still quit) and reports the chosen Action.
package pause

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/ui"
	"github.com/pomquest/internal/ui/help"
)

// Action is what the user picked from the pause menu.
type Action int

const (
	// ActionNone means nothing was chosen yet.
	ActionNone Action = iota
	// ActionResume closes the menu and resumes.
	ActionResume
	// ActionQuit asks the screen to save and quit.
	ActionQuit
)

// Item is one selectable menu entry.
type Item struct {
	Label  string
	Key    string // shortcut shown next to the label, e.g. "p"
	Action Action
}

var (
	upKey     = key.NewBinding(key.WithKeys("k", "up"))
	downKey   = key.NewBinding(key.WithKeys("j", "down", "tab"))
	selectKey = key.NewBinding(key.WithKeys("enter", " "))
	resumeKey = key.NewBinding(key.WithKeys("p", "esc"))
	quitKey   = key.NewBinding(key.WithKeys("q"))
)

// DefaultItems are the standard pause menu entries.
func DefaultItems() []Item {
	return []Item{
		{Label: "Resume", Key: "p/esc", Action: ActionResume},
		{Label: "Save & quit", Key: "q", Action: ActionQuit},
	}
}

// Model holds the pause menu state for one screen.
type Model struct {
	Theme    ui.Theme
	Title    string
	Subtitle string
	Items    []Item
	Cursor   int
	Visible  bool
}

// New builds a pause menu with the default items.
func New(theme ui.Theme) Model {
	return Model{Theme: theme, Title: "Paused", Items: DefaultItems()}
}

// WithTheme returns a copy using the given theme.
func (m Model) WithTheme(theme ui.Theme) Model {
	m.Theme = theme
	return m
}

// WithSubtitle returns a copy with the line shown under the title.
func (m Model) WithSubtitle(s string) Model {
	m.Subtitle = s
	return m
}

// Open shows the menu with the cursor on the first item.
func (m *Model) Open() {
	m.Visible = true
	m.Cursor = 0
}

// Close hides the menu.
func (m *Model) Close() { m.Visible = false }

func (m Model) items() []Item {
	if len(m.Items) == 0 {
		return DefaultItems()
	}
	return m.Items
}

// Update handles keys while the menu is visible. It returns handled=true when
// the message was consumed, plus the chosen action (ActionNone if none). The
// menu closes itself once an action is chosen.
func (m Model) Update(msg tea.Msg) (Model, Action, bool) {
	if !m.Visible {
		return m, ActionNone, false
	}
	if _, isMouse := msg.(tea.MouseMsg); isMouse {
		return m, ActionNone, true
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, ActionNone, false
	}
	if k.String() == "ctrl+c" {
		m.Visible = false
		return m, ActionNone, false
	}

	items := m.items()
	var action Action
	switch {
	case key.Matches(k, upKey):
		m.Cursor = (m.Cursor - 1 + len(items)) % len(items)
	case key.Matches(k, downKey):
		m.Cursor = (m.Cursor + 1) % len(items)
	case key.Matches(k, selectKey):
		action = items[m.Cursor].Action
	case key.Matches(k, resumeKey):
		action = ActionResume
	case key.Matches(k, quitKey):
		action = ActionQuit
	}
	if action != ActionNone {
		m.Visible = false
	}
	return m, action, true
}

// Popup renders the boxed menu (without positioning).
func (m Model) Popup() string {
	titleStyle := lipgloss.NewStyle().Foreground(m.Theme.Headings).Bold(true)
	mutedStyle := lipgloss.NewStyle().Foreground(m.Theme.Muted)
	itemStyle := lipgloss.NewStyle().Foreground(m.Theme.Text)
	selStyle := lipgloss.NewStyle().Foreground(m.Theme.Secondary).Bold(true)
	keyStyle := lipgloss.NewStyle().Foreground(m.Theme.Muted)

	items := m.items()
	labelW := 0
	for _, it := range items {
		if w := lipgloss.Width(it.Label); w > labelW {
			labelW = w
		}
	}

	title := m.Title
	if title == "" {
		title = "Paused"
	}
	rows := []string{titleStyle.Render(title)}
	if m.Subtitle != "" {
		rows = append(rows, mutedStyle.Render(m.Subtitle))
	}
	rows = append(rows, "")
	for i, it := range items {
		cursor, style := "  ", itemStyle
		if i == m.Cursor {
			cursor, style = icon.GetNerdFont(icon.KeyPointRight)+" ", selStyle
		}
		pad := strings.Repeat(" ", labelW-lipgloss.Width(it.Label))
		row := style.Render(cursor+it.Label) + pad
		if it.Key != "" {
			row += "  " + keyStyle.Render(it.Key)
		}
		rows = append(rows, row)
	}
	rows = append(rows, "", mutedStyle.Render("j/k move · enter select"))

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.Theme.Primary).
		Padding(0, 2).
		Render(strings.Join(rows, "\n"))
}

// View returns base unchanged when hidden, otherwise base with the menu drawn
// centered on top.
func (m Model) View(base string, width, height int) string {
	if !m.Visible {
		return base
	}
	return help.Overlay(base, m.Popup(), width, height)
}
