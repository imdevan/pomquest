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
	// ActionRestart asks the screen to restart from the beginning.
	ActionRestart
	// ActionQuit asks the screen to save and quit.
	ActionQuit
)

// Item is one selectable menu entry.
type Item struct {
	Label  string
	Key    string // shortcut shown next to the label, e.g. "p"
	Action Action
	// Confirm, when set, is the question asked before the action is taken.
	Confirm string
}

var (
	upKey      = key.NewBinding(key.WithKeys("k", "up"))
	downKey    = key.NewBinding(key.WithKeys("j", "down", "tab"))
	selectKey  = key.NewBinding(key.WithKeys("enter", " "))
	resumeKey  = key.NewBinding(key.WithKeys("p", "esc"))
	restartKey = key.NewBinding(key.WithKeys("r"))
	quitKey    = key.NewBinding(key.WithKeys("q"))

	yesKey    = key.NewBinding(key.WithKeys("y", "Y"))
	noKey     = key.NewBinding(key.WithKeys("n", "N", "esc"))
	toggleKey = key.NewBinding(key.WithKeys("h", "l", "left", "right", "j", "k", "up", "down", "tab"))
)

// DefaultItems are the standard pause menu entries.
func DefaultItems() []Item {
	return []Item{
		{Label: "Resume", Key: "p/esc", Action: ActionResume},
		{Label: "Restart", Key: "r", Action: ActionRestart, Confirm: "Restart the quest? The timer resets to 00:00."},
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

	// confirming is the item awaiting a yes/no answer (nil when none).
	confirming *Item
	// confirmYes is true when "Yes" is highlighted in the prompt.
	confirmYes bool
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
	m.confirming = nil
}

// Confirming reports whether the menu is showing an "are you sure?" prompt.
func (m Model) Confirming() bool { return m.confirming != nil }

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

	if m.confirming != nil {
		return m.updateConfirm(k)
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
	case key.Matches(k, restartKey):
		action = ActionRestart
	case key.Matches(k, quitKey):
		action = ActionQuit
	}
	return m.choose(action)
}

// choose takes action, or asks first when its item needs confirming.
func (m Model) choose(action Action) (Model, Action, bool) {
	if action == ActionNone {
		return m, ActionNone, true
	}
	for _, it := range m.items() {
		if it.Action == action && it.Confirm != "" {
			item := it
			m.confirming = &item
			m.confirmYes = false // default to the safe answer
			return m, ActionNone, true
		}
	}
	m.Visible = false
	return m, action, true
}

func (m Model) updateConfirm(k tea.KeyMsg) (Model, Action, bool) {
	switch {
	case key.Matches(k, yesKey):
		m.confirmYes = true
	case key.Matches(k, noKey):
		m.confirmYes = false
	case key.Matches(k, toggleKey):
		m.confirmYes = !m.confirmYes
		return m, ActionNone, true
	case key.Matches(k, selectKey):
	default:
		return m, ActionNone, true
	}
	action := m.confirming.Action
	m.confirming = nil
	if !m.confirmYes {
		return m, ActionNone, true
	}
	m.Visible = false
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
	if m.confirming != nil {
		return m.box(append(rows, m.confirmRows(itemStyle, selStyle, mutedStyle)...))
	}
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
	return m.box(rows)
}

func (m Model) confirmRows(text, sel, muted lipgloss.Style) []string {
	pointer := icon.GetNerdFont(icon.KeyPointRight) + " "
	yes, no := text.Render("  Yes"), text.Render("  No")
	if m.confirmYes {
		yes = sel.Render(pointer + "Yes")
	} else {
		no = sel.Render(pointer + "No")
	}
	return []string{
		text.Render(m.confirming.Confirm),
		"",
		yes + "    " + no,
		"",
		muted.Render("y/n · enter confirm · esc cancel"),
	}
}

func (m Model) box(rows []string) string {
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
