package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/pomquest/internal/adapters/alarm"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/ui"
	"github.com/pomquest/internal/ui/help"
	"github.com/pomquest/internal/ui/soundpicker"
)

// ViewState tracks which sub-view is active on the Settings screen.
type ViewState int

const (
	StateMain ViewState = iota
	StateConfirmReset
	StatePickSound
)

// Choice represents an item selected on the settings menu.
type Choice int

const (
	ChoiceReset Choice = iota
	ChoiceQuestAlarm
	ChoiceRestAlarm
	ChoicePartySize
	ChoiceCredits
	ChoiceBack
)

type settingsSelectMsg struct {
	choice Choice
}

// Model represents the Settings UI screen.
type Model struct {
	Theme        ui.Theme
	Responsive   *ui.ResponsiveManager
	DBPath       string
	Choices      []string
	Cursor       int
	FocusedIndex int
	Selected     Choice
	State        ViewState
	ConfirmReset ui.ConfirmationModel
	// AlarmEnabled mirrors the alarm config option.
	AlarmEnabled bool
	// QuestAlarm and RestAlarm are a sound file or folder ("" = terminal bell).
	QuestAlarm string
	RestAlarm  string
	// SaveSetting writes a setting to the config file. nil keeps changes in
	// memory only.
	SaveSetting func(key, value string) error
	// Picker chooses the sound for the PickingFor alarm in StatePickSound.
	Picker       soundpicker.Model
	PickingFor   Choice
	PartySize    int
	StatusNotice string
	Quitted      bool
	Width        int
	Height       int
	Help         help.Model
}

// NewModel initializes the Settings screen with default options.
func NewModel(cfg domain.Config) Model {
	return NewModelWithDBPath(cfg, app.DefaultDBPath())
}

// NewModelWithDBPath initializes Settings screen with a custom SQLite database path.
func NewModelWithDBPath(cfg domain.Config, dbPath string) Model {
	theme := ui.ThemeFromConfig(cfg)
	m := Model{
		Theme:        theme,
		Responsive:   ui.NewResponsiveManager(80),
		DBPath:       dbPath,
		Cursor:       0,
		FocusedIndex: -1,
		Selected:     -1,
		State:        StateMain,
		ConfirmReset: ui.NewConfirmationModel("Reset Game Data?", "Are you sure you want to reset all game data and auto-migrate the database?", theme).WithBorderless(true),
		AlarmEnabled: cfg.Alarm,
		QuestAlarm:   cfg.QuestAlarm,
		RestAlarm:    cfg.RestAlarm,
		PartySize:    app.PartySizeMin,
		Width:        80,
		Height:       24,
	}
	m.loadPartySize()
	m.updateChoices()
	return m
}

func (m *Model) updateChoices() {
	m.Choices = []string{
		"1. ♻  Reset Game Data (SQL DB)",
		fmt.Sprintf("2. 🔔 Quest Alarm: %s", m.alarmStatus(m.QuestAlarm)),
		fmt.Sprintf("3. 💤 Rest Alarm: %s", m.alarmStatus(m.RestAlarm)),
		fmt.Sprintf("4. 👥 Party Size: %s", partySizeStatus(m.PartySize)),
		"5. 📜 Credits & License",
		"6. ⬅  Back to Hearth",
	}
}

// loadPartySize reads the active party's max size from the DB.
func (m *Model) loadPartySize() {
	party, err := app.LoadActivePartyFromPath(m.DBPath)
	if err != nil {
		return
	}
	m.PartySize = app.ClampPartySize(party.MaxPartySize)
}

// setPartySize stores a new party size (wrapping within 1-4) and updates the menu.
func (m *Model) setPartySize(size int) {
	if size > app.PartySizeLimit {
		size = app.PartySizeMin
	} else if size < app.PartySizeMin {
		size = app.PartySizeLimit
	}
	stored, err := app.SetPartySizeToPath(m.DBPath, size)
	if err != nil {
		m.StatusNotice = fmt.Sprintf("❌ Failed to save party size: %v", err)
		return
	}
	m.PartySize = stored
	m.StatusNotice = fmt.Sprintf("👥 Party Size: %s", partySizeStatus(m.PartySize))
	m.updateChoices()
}

// SetDimensions updates responsive dimensions for the settings view.
func (m *Model) SetDimensions(width, height int) {
	m.Width = width
	m.Height = height
	if m.Responsive != nil {
		m.Responsive.SetWidth(width)
	}
	if m.State == StatePickSound {
		m.Picker.SetSize(width, height)
	}
}

// Init clears the screen when entering the settings view.
func (m Model) Init() tea.Cmd {
	return tea.ClearScreen
}

// Update handles messages and input for the settings screen.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var handled bool
	if m.Help, handled = m.Help.Update(msg); handled {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetDimensions(msg.Width, msg.Height)
		return m, nil
	case settingsSelectMsg:
		m.FocusedIndex = -1
		return m.handleChoiceSelection(msg.choice)
	}

	switch m.State {
	case StateMain:
		return m.updateMain(msg)
	case StateConfirmReset:
		return m.updateConfirmReset(msg)
	case StatePickSound:
		return m.updatePickSound(msg)
	}

	return m, nil
}

func (m Model) updateMain(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		if m.FocusedIndex != -1 {
			return m, nil
		}
		menuComp := ui.NewMenuComponent(m.Theme, m.Choices, m.Cursor)
		menuComp.IDPrefix = "settings_menu"
		if newCursor, clicked := menuComp.HandleMouse(msg); clicked {
			m.Cursor = newCursor
			return m.triggerChoiceSelection(Choice(newCursor))
		} else if newCursor != m.Cursor {
			m.Cursor = newCursor
		}
		return m, nil

	case tea.KeyMsg:
		if m.FocusedIndex != -1 {
			return m, nil
		}
		switch msg.String() {
		case "q", "esc", "b", "backspace", "ctrl+c":
			m.Quitted = true
			m.Selected = ChoiceBack
			return m, nil

		case "up", "k":
			if m.Cursor > 0 {
				m.Cursor--
			} else {
				m.Cursor = len(m.Choices) - 1
			}

		case "down", "j":
			if m.Cursor < len(m.Choices)-1 {
				m.Cursor++
			} else {
				m.Cursor = 0
			}

		case "1", "r":
			m.Cursor = 0
			return m.triggerChoiceSelection(ChoiceReset)
		case "2", "a":
			m.Cursor = 1
			return m.triggerChoiceSelection(ChoiceQuestAlarm)
		case "3", "z":
			m.Cursor = 2
			return m.triggerChoiceSelection(ChoiceRestAlarm)
		case "4", "p":
			m.Cursor = 3
			return m.triggerChoiceSelection(ChoicePartySize)
		case "5", "c":
			m.Cursor = 4
			return m.triggerChoiceSelection(ChoiceCredits)
		case "6":
			m.Cursor = 5
			return m.triggerChoiceSelection(ChoiceBack)

		case "left", "h", "-":
			if Choice(m.Cursor) == ChoicePartySize {
				m.setPartySize(m.PartySize - 1)
			}
		case "right", "l", "+", "=":
			if Choice(m.Cursor) == ChoicePartySize {
				m.setPartySize(m.PartySize + 1)
			}

		case "enter", "space":
			return m.triggerChoiceSelection(Choice(m.Cursor))
		}
	}
	return m, nil
}

func (m Model) triggerChoiceSelection(choice Choice) (tea.Model, tea.Cmd) {
	m.Cursor = int(choice)
	m.FocusedIndex = int(choice)
	m.Selected = choice
	return m, tea.Tick(120*time.Millisecond, func(t time.Time) tea.Msg {
		return settingsSelectMsg{choice: choice}
	})
}

func (m Model) handleChoiceSelection(choice Choice) (tea.Model, tea.Cmd) {
	m.Selected = choice
	switch choice {
	case ChoiceReset:
		m.State = StateConfirmReset
		m.ConfirmReset = ui.NewConfirmationModel(
			"Reset Game Data?",
			"Are you sure you want to reset all game data and auto-migrate the database?",
			m.Theme,
		).WithBorderless(true)
	case ChoiceQuestAlarm:
		m.openPicker(choice, m.QuestAlarm)
	case ChoiceRestAlarm:
		m.openPicker(choice, m.RestAlarm)
	case ChoicePartySize:
		m.setPartySize(m.PartySize + 1)
	case ChoiceCredits:
		m.StatusNotice = "📜 PomQuest • Built with Charm Bubble Tea & LipGloss • MIT License"
	case ChoiceBack:
		m.Quitted = true
	}
	return m, nil
}

func (m Model) updateConfirmReset(msg tea.Msg) (tea.Model, tea.Cmd) {
	updated, cmd := m.ConfirmReset.Update(msg)
	if updatedConfirm, ok := updated.(ui.ConfirmationModel); ok {
		m.ConfirmReset = updatedConfirm
		if cmd != nil {
			if _, isQuit := cmd().(tea.QuitMsg); isQuit {
				confirmed := m.ConfirmReset.ChoiceValue()
				if confirmed {
					_, err := app.ResetAndMigrateDB(m.DBPath)
					if err != nil {
						m.StatusNotice = fmt.Sprintf("❌ Failed to reset database: %v", err)
					} else {
						m.StatusNotice = "✅ Local SQLite DB reset and auto-migrated successfully!"
					}
					m.loadPartySize()
					m.updateChoices()
				} else {
					m.StatusNotice = "Reset cancelled."
				}
				m.State = StateMain
				return m, nil
			}
		}
	}
	return m, cmd
}

// alarmName returns the display name of an alarm choice.
func alarmName(choice Choice) string {
	if choice == ChoiceRestAlarm {
		return "Rest Alarm"
	}
	return "Quest Alarm"
}

func (m *Model) openPicker(choice Choice, current string) {
	m.State = StatePickSound
	m.StatusNotice = ""
	m.PickingFor = choice
	m.Picker = soundpicker.New(m.Theme, alarmName(choice)+": choose a sound file or folder", current)
	m.Picker.SetSize(m.Width, m.Height)
}

func (m Model) updatePickSound(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	var action soundpicker.Action
	m.Picker, action = m.Picker.Update(keyMsg)
	switch action {
	case soundpicker.ActionSelect:
		m.setAlarm(m.PickingFor, m.Picker.Path)
		m.State = StateMain
	case soundpicker.ActionClear:
		m.setAlarm(m.PickingFor, "")
		m.State = StateMain
	case soundpicker.ActionCancel:
		m.State = StateMain
	}
	return m, nil
}

// setAlarm stores the sound for an alarm in the config file and the menu.
func (m *Model) setAlarm(choice Choice, path string) {
	setting, field := "quest_alarm", &m.QuestAlarm
	if choice == ChoiceRestAlarm {
		setting, field = "rest_alarm", &m.RestAlarm
	}
	if m.SaveSetting != nil {
		if err := m.SaveSetting(setting, path); err != nil {
			m.StatusNotice = ansi.Truncate(fmt.Sprintf("❌ Failed to save alarm: %v", err), max(m.Width-4, 20), "…")
			return
		}
	}
	*field = path
	m.StatusNotice = fmt.Sprintf("🔔 %s: %s", alarmName(choice), m.alarmStatus(path))
	m.updateChoices()
}

// alarmStatus describes an alarm setting for the menu.
func (m Model) alarmStatus(setting string) string {
	status := "Terminal bell"
	if path := alarm.ExpandPath(setting); path != "" {
		status = ansi.Truncate(filepath.Base(path), 28, "…")
		if info, err := os.Stat(path); err != nil {
			status += " (missing)"
		} else if info.IsDir() {
			status += " (random)"
		}
	}
	if !m.AlarmEnabled {
		status += " [alarms off]"
	}
	return status
}

func partySizeStatus(size int) string {
	if size == 1 {
		return "1 hero"
	}
	return fmt.Sprintf("%d heroes", size)
}

// HelpKeys lists every keybinding for the current sub-view, shown in the "?" popup.
func (m Model) HelpKeys() []key.Binding {
	if m.State == StateConfirmReset {
		return []key.Binding{
			help.Bind("←/→ h/l", "choose"),
			help.Bind("y", "yes, reset"),
			help.Bind("n/esc", "no, cancel"),
			help.Bind("enter", "confirm choice"),
		}
	}
	if m.State == StatePickSound {
		return m.Picker.HelpKeys()
	}
	return []key.Binding{
		help.Bind("↑/↓ k/j", "navigate"),
		help.Bind("enter/space", "select"),
		help.Bind("1-6", "quick select"),
		help.Bind("r", "reset database"),
		help.Bind("a", "choose quest alarm"),
		help.Bind("z", "choose rest alarm"),
		help.Bind("p", "cycle party size (1-4)"),
		help.Bind("←/→ h/l", "change party size"),
		help.Bind("c", "credits"),
		help.Bind("q/esc/b", "back"),
	}
}

// View renders the Settings screen view.
func (m Model) View() string {
	return m.Help.WithTheme(m.Theme).WithKeys(m.HelpKeys()...).View(m.view(), m.Width, m.Height)
}

func (m Model) view() string {
	if m.Quitted {
		return ""
	}

	w := m.Width
	if w <= 0 {
		w = 80
	}

	rm := m.Responsive
	if rm == nil {
		rm = ui.NewResponsiveManager(w)
	}

	if rm.IsAtMost(ui.BreakpointSM) {
		msgStyle := lipgloss.NewStyle().
			Foreground(m.Theme.Text).
			Align(lipgloss.Center)

		paneStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(m.Theme.Border).
			Padding(1, 2).
			Width(max(w-2, 10)).
			Align(lipgloss.Center)

		content := paneStyle.Render(msgStyle.Render("This terminal width is not currently supported."))
		if m.Height > 0 {
			return ui.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, content)
		}
		return content
	}

	headerComp := NewHeaderComponent(m.Theme)

	helpHint := m.Help.WithTheme(m.Theme).Hint()

	if m.State == StateConfirmReset || m.State == StatePickSound {
		body := m.ConfirmReset.View()
		if m.State == StatePickSound {
			body = m.Picker.View()
		}
		var sb strings.Builder
		sb.WriteString(headerComp.View())
		sb.WriteString(body + "\n")
		sb.WriteString(helpHint)

		contentStyle := lipgloss.NewStyle().Align(lipgloss.Left)
		content := contentStyle.Render(sb.String())

		if m.Width > 0 && m.Height > 0 {
			return ui.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, content)
		}
		return content
	}

	// Find the maximum line width of all other text on the page (sans margin)
	otherTexts := []string{
		headerComp.View(),
		helpHint,
	}
	if m.StatusNotice != "" {
		otherTexts = append(otherTexts, m.StatusNotice)
	}

	maxOtherWidth := 0
	for _, txt := range otherTexts {
		for _, line := range strings.Split(txt, "\n") {
			w := lipgloss.Width(strings.TrimSpace(line))
			if w > maxOtherWidth {
				maxOtherWidth = w
			}
		}
	}

	menuWidth := maxOtherWidth
	// Fit the longest label on one line: 4 columns of padding, 2 of border.
	for _, choice := range m.Choices {
		menuWidth = max(menuWidth, lipgloss.Width(choice)+6)
	}
	if m.Width > 0 && m.Width-4 < menuWidth {
		menuWidth = m.Width - 4
	}
	if menuWidth < 30 {
		menuWidth = 30
	}
	menuComp := NewMenuComponent(m.Theme, m.Choices, m.Cursor).WithFocusedIndex(m.FocusedIndex).WithWidth(menuWidth)

	var sb strings.Builder
	sb.WriteString(headerComp.View())
	sb.WriteString(menuComp.View() + "\n")

	if m.StatusNotice != "" {
		sb.WriteString("\n" + lipgloss.NewStyle().Foreground(m.Theme.TextHighlight).Render(m.StatusNotice) + "\n")
	}

	sb.WriteString(helpHint)

	contentStyle := lipgloss.NewStyle().Align(lipgloss.Left)
	content := contentStyle.Render(sb.String())

	if m.Width > 0 && m.Height > 0 {
		return ui.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, content)
	}

	return content
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
