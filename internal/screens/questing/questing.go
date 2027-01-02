package questing

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pomquest/internal/adapters/alarm"
	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/adapters/mouse"
	"github.com/pomquest/internal/adapters/tmux"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/dungeon"
	"github.com/pomquest/internal/sacred_texts"
	"github.com/pomquest/internal/ui"
	"github.com/pomquest/internal/ui/dice_animation"
	"github.com/pomquest/internal/ui/help"
	"github.com/pomquest/internal/ui/pause"
	"github.com/rivo/uniseg"
)

var AnimDuration = 500 * time.Millisecond

type (
	tickMsg     time.Time
	charTickMsg struct{}
	diceTickMsg struct{}
	animTickMsg struct {
		HeroIdx int
	}
)

// maxLogLines caps how many log lines are kept in memory and in the DB.
const maxLogLines = 50

// Model represents the active questing UI screen.
type Model struct {
	Theme              ui.Theme
	Responsive         *ui.ResponsiveManager
	LogTitle           string
	LogMessages        []string
	Heroes             []ui.HeroCardData
	Supplies           ui.PartyCardData
	ProgressData       QuestProgressData
	Paused             bool
	Quitted            bool
	Width              int
	Height             int
	Help               help.Model
	PauseMenu          pause.Model
	CharDelay          int
	DungeonState       string
	TurnPhase          string
	CurrentRoom        int
	ActiveHeroIdx      int
	AutoTickCounter    int
	TurnTickSecs       int
	ActiveMonsters     []app.Monster
	isTyping           bool
	activeAction       string
	activeCharIdx      int
	pendingActions     []string
	DBPath             string
	PartyID            uint
	GameStateID        uint
	QuestID            uint
	partyHeroes        []app.Hero
	rng                *rand.Rand
	TurnQueue          []dungeon.Combatant
	CurrentTurnIdx     int
	StepPhase          int
	TurnCycleState     dungeon.TurnCycleState
	activeDiceAnimator *dice_animation.LineAnimator
	LogScrollOffset    int
	// savedLogs are the log rows as last written to the DB; logsDropped counts
	// lines trimmed off the front of LogMessages since then. Together they let
	// a save write only the lines that changed.
	savedLogs       []app.GameLog
	logsDropped     int
	tmux            *tmux.Adapter
	tmuxProgressBar bool
	tmuxInverted    bool
	// heroCards caches the hero cards render. A pointer, so the copies of the
	// model made by each Update share it.
	heroCards *heroCardsCache
	// supplies caches the supplies card render, shared like heroCards.
	supplies *suppliesCache
	// Unfocused is set while the terminal has lost focus. The typewriter and
	// dice animations then finish at once instead of animating unseen, so
	// the quest (whose timer waits on typing) keeps its pace.
	Unfocused    bool
	alarmEnabled bool
	questAlarm   string
	restAlarm    string
	alarm        *alarm.Player
	// End of chapter screen (chapter.go). resumeState is the DungeonState to
	// return to when the party explores on.
	chapterIdx  int
	resumeState string
	// showSummary is set while that screen shows the floor or rest summary
	// (summary.go), before the options.
	showSummary bool
	// floor is what the party has collected and felled since the timer started.
	floor app.FloorSpoils
	// rest is what the party has gained during the current or last rest.
	rest app.RestTally
	// restOver is set while that screen follows a rest instead of a quest timer.
	restOver bool
	// timers are the lengths of the options on that screen, and of the quest to
	// go back to when restarting from a rest.
	timers domain.Timers
}

// NewModel initializes the questing screen using default DB path.
func NewModel(cfg domain.Config) Model {
	return NewModelWithDBPath(cfg, app.DefaultDBPath())
}

// NewModelWithDBPath initializes the questing screen using data loaded from SQLite DB.
func NewModelWithDBPath(cfg domain.Config, dbPath string) Model {
	theme := ui.ThemeFromConfig(cfg)
	if dbPath == "" {
		dbPath = app.DefaultDBPath()
	}

	src := rand.NewSource(time.Now().UnixNano())
	rng := rand.New(src)

	party, _ := app.LoadActivePartyFromPath(dbPath)
	gameState, _ := app.LoadActiveGameStateFromPath(dbPath)

	var heroes []ui.HeroCardData
	var totalCurrentHP, totalMaxHP int

	partyHeroes := party.Heroes
	for _, h := range partyHeroes {
		iconStr := h.Icon
		if iconStr == "" {
			iconStr = sacred_texts.GetClassArchetype(h.Class).Icon(icon.ModeNerdFont)
		}
		status := h.Status
		if status == "" {
			status = "Healthy"
		}
		if h.IsDead || h.HP <= 0 {
			status = "Dead"
		}
		totalCurrentHP += h.HP
		totalMaxHP += h.MaxHP

		heroes = append(heroes, ui.HeroCardData{
			Name:     h.Name,
			Class:    h.Class,
			Level:    h.Level,
			HP:       h.HP,
			MaxHP:    h.MaxHP,
			Attack:   h.Attack,
			Armor:    h.Armor,
			Status:   status,
			IsDead:   h.IsDead || h.HP <= 0,
			Icon:     iconStr,
			IsActive: false,
		})
	}

	if len(heroes) == 0 {
		h1 := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: "jimmothy", Icon: "🛡️"}, HP: 10, MaxHP: 10, Attack: 2, Armor: 2}, Class: "fighter", Level: 2, Status: "Healthy"}
		h2 := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: "applebee", Icon: "🧙"}, HP: 6, MaxHP: 6, Attack: 3, Armor: 0}, Class: "wizard", Level: 1, Status: "Healthy"}
		h3 := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: "pam", Icon: "🏹"}, HP: 8, MaxHP: 8, Attack: 3, Armor: 0}, Class: "ranger", Level: 1, Status: "Healthy"}
		h4 := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: "sam", Icon: "🗡️"}, HP: 0, MaxHP: 8, Attack: 3, Armor: 0}, Class: "rouge", Level: 2, Status: "Dead", IsDead: true}
		partyHeroes = []app.Hero{h1, h2, h3, h4}
		for _, h := range partyHeroes {
			heroes = append(heroes, ui.HeroCardData{
				Name:     h.Name,
				Class:    h.Class,
				Level:    h.Level,
				HP:       h.HP,
				MaxHP:    h.MaxHP,
				Attack:   h.Attack,
				Armor:    h.Armor,
				Status:   h.Status,
				IsDead:   h.IsDead,
				Icon:     h.Icon,
				IsActive: false,
			})
		}
		totalCurrentHP = 24
		totalMaxHP = 32
	}

	var magicItems, treasureChests int
	if gameState.Hoard != nil {
		magicItems = gameState.Hoard.MagicItems
		treasureChests = gameState.Hoard.TreasureChests
	}

	supplies := ui.PartyCardData{
		Coins:            party.Coins,
		FoodLbs:          party.FoodLbs,
		Diet:             party.Diet,
		Pace:             party.Pace,
		SpareParts:       party.SpareParts,
		Oxen:             party.Oxen,
		Regents:          party.Regents,
		Potions:          party.Potions,
		Loot:             party.Loot,
		Rope:             party.Rope,
		Bombs:            party.Bombs,
		Shovels:          party.Shovels,
		ItemUsage:        party.ItemUsage,
		Greed:            party.Greed,
		MagicItems:       magicItems,
		TreasureChests:   treasureChests,
		CurrentHP:        totalCurrentHP,
		MaxHP:            totalMaxHP,
		CurrentPartySize: party.CurrentPartySize,
		MaxPartySize:     party.MaxPartySize,
	}

	destination := ""
	terrain := "🌲"
	weather := "☀️"
	hazards := "mud, rain"

	currentSecs := 0
	totalSecs := cfg.Timers.Work()
	currentRoom := 1
	dungeonState := "Entering"
	var questID uint
	var floor app.FloorSpoils
	var rest app.RestTally

	if gameState.CurrentQuest != nil {
		questID = gameState.CurrentQuest.ID
		floor = gameState.CurrentQuest.Floor
		rest = gameState.CurrentQuest.Rest
		if gameState.CurrentQuest.Title != "" {
			destination = gameState.CurrentQuest.Title
		}
		if gameState.CurrentQuest.Biome != "" {
			terrain = gameState.CurrentQuest.Biome
		}
		if gameState.CurrentQuest.ElapsedSecs > 0 {
			currentSecs = gameState.CurrentQuest.ElapsedSecs
		}
		if gameState.CurrentQuest.TotalSecs > 0 {
			totalSecs = gameState.CurrentQuest.TotalSecs
		}
		// --time also applies to a quest in progress. If it is already past the
		// new length its clock starts over, so the timer still runs out. A
		// quest whose timer has finished is left alone, and so is a rest.
		resting := gameState.CurrentQuest.DungeonState == stateResting
		if work := cfg.Timers.WorkSecs; work > 0 && currentSecs < totalSecs && !resting {
			totalSecs = work
			if currentSecs >= totalSecs {
				currentSecs = 0
			}
		}
		if gameState.CurrentQuest.CurrentRoom > 0 {
			currentRoom = gameState.CurrentQuest.CurrentRoom
		}
		if gameState.CurrentQuest.DungeonState != "" {
			dungeonState = gameState.CurrentQuest.DungeonState
		}
	}

	if destination == "" {
		if gameState.CurrentLocation != nil && gameState.CurrentLocation.Name != "" {
			destination = gameState.CurrentLocation.Name
			if gameState.CurrentLocation.Biome != "" {
				terrain = gameState.CurrentLocation.Biome
			}
		}
	}
	if destination == "" {
		destination = dungeon.GenerateDungeonNameWithRand(rng)
	}

	// A quest whose timer has finished opens on the end of chapter screen.
	resumeState := "Entering"
	restOver := false
	if currentSecs >= totalSecs && dungeonState != "Defeat" && dungeonState != "Completed" {
		if dungeonState == stateResting {
			restOver = true
		} else {
			resumeState = dungeonState
		}
		dungeonState = "Completed"
	}

	progressData := QuestProgressData{
		Destination: destination,
		CurrentSecs: currentSecs,
		TotalSecs:   totalSecs,
		Weather:     weather,
		Terrain:     terrain,
		Hazards:     hazards,
		DaysPassed:  12,
		Width:       72,
	}

	savedLogs, _ := app.LoadGameLogRowsFromPath(dbPath, gameState.ID)
	logs := make([]string, len(savedLogs))
	for i, row := range savedLogs {
		logs[i] = row.Message
	}
	if len(logs) == 0 {
		logs = []string{
			fmt.Sprintf("🏰 The Party enters %s...", destination),
		}
	}

	m := Model{
		Theme:         theme,
		Responsive:    ui.NewResponsiveManager(80),
		DBPath:        dbPath,
		CharDelay:     cfg.CharDelay,
		LogTitle:      "12, Jan, 1000 A.P.",
		LogMessages:   logs,
		Heroes:        heroes,
		Supplies:      supplies,
		ProgressData:  progressData,
		Width:         80,
		Height:        24,
		DungeonState:  dungeonState,
		TurnPhase:     "hero",
		CurrentRoom:   currentRoom,
		ActiveHeroIdx: 0,
		TurnTickSecs:  0,
		PartyID:       party.ID,
		GameStateID:   gameState.ID,
		QuestID:       questID,
		partyHeroes:   partyHeroes,
		rng:           rng,
		PauseMenu:     pause.New(theme),
		savedLogs:     savedLogs,
		heroCards:     &heroCardsCache{},
		supplies:      &suppliesCache{},

		resumeState: resumeState,
		showSummary: true,
		floor:       floor,
		rest:        rest,
		restOver:    restOver,
		timers:      cfg.Timers,
	}

	m.refreshStatusBadges()

	if cfg.UpdateTmuxWindow {
		m.tmux = tmux.New()
		m.tmuxProgressBar = cfg.TmuxProgressBar
		m.tmuxInverted = cfg.TmuxInverted
	}

	m.alarmEnabled = cfg.Alarm
	m.questAlarm = cfg.QuestAlarm
	m.restAlarm = cfg.RestAlarm

	if cfg.CharDelay > 0 && len(logs) > 0 {
		m.activeAction = logs[len(logs)-1]
		m.activeCharIdx = 1
		m.isTyping = true
	}

	return m
}

func (m *Model) SetDimensions(width, height int) {
	m.Width = width
	m.Height = height
	if m.Responsive != nil {
		m.Responsive.SetWidth(width)
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{
		tea.ClearScreen,
		mouse.EnableMouseCmd(),
		tea.Tick(time.Second, func(t time.Time) tea.Msg {
			return tickMsg(t)
		}),
		m.tmuxCmd(),
	}
	if m.isTyping && m.CharDelay > 0 {
		cmds = append(cmds, m.charTickCmd())
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Any key silences a ringing alarm and does nothing else, except the quit
	// keys, which also quit. This comes before the popups so it always works.
	if k, ok := msg.(tea.KeyMsg); ok && m.AlarmRinging() {
		m.StopAlarm()
		if s := k.String(); s != "q" && s != "ctrl+c" {
			return m, nil
		}
	}

	var handled bool
	if m.Help, handled = m.Help.Update(msg); handled {
		return m, nil
	}

	var action pause.Action
	if m.PauseMenu, action, handled = m.PauseMenu.Update(msg); handled {
		switch action {
		case pause.ActionResume:
			m.Paused = false
			m.saveCurrentState()
			return m, m.tmuxCmd()
		case pause.ActionRestart:
			cmd := m.restart()
			return m, tea.Batch(cmd, m.tmuxCmd())
		case pause.ActionQuit:
			return m, m.quit()
		}
		return m, nil
	}

	if m.ChapterEnded() {
		if cmd, handled := m.updateChapter(msg); handled {
			return m, cmd
		}
	}

	switch msg := msg.(type) {
	case tea.MouseMsg:
		mouseEvt := mouse.ParseEvent(msg)
		switch mouseEvt.Type {
		case mouse.EventScrollUp:
			m.LogScrollOffset++
			return m, nil

		case mouse.EventScrollDown:
			if m.LogScrollOffset > 0 {
				m.LogScrollOffset--
				if m.LogScrollOffset == 0 {
					cmd := m.exitScrollMode()
					return m, cmd
				}
			}
			return m, nil
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.Responsive.SetWidth(msg.Width)
		return m, nil

	case animTickMsg:
		if msg.HeroIdx >= 0 && msg.HeroIdx < len(m.Heroes) {
			m.Heroes[msg.HeroIdx].AnimState = ui.HeroAnimationState{Type: ui.AnimNone}
		}
		return m, nil

	case diceTickMsg:
		if m.activeDiceAnimator != nil {
			if m.Unfocused {
				m.activeDiceAnimator.Finish()
			} else {
				m.activeDiceAnimator.Tick(m.activeDiceAnimator.FrameInterval())
			}
			if m.activeDiceAnimator.IsFinished() {
				targetIdx := m.activeDiceAnimator.TargetLineIdx
				if targetIdx >= 0 && targetIdx < len(m.LogMessages) {
					m.LogMessages[targetIdx] = m.activeDiceAnimator.Render()
				}
				m.activeDiceAnimator = nil
				if m.isTyping {
					return m, m.charTickCmd()
				}
				return m, nil
			}
			return m, tea.Tick(m.activeDiceAnimator.FrameInterval(), func(t time.Time) tea.Msg {
				return diceTickMsg{}
			})
		}
		return m, nil

	case charTickMsg:
		if m.isTyping && m.CharDelay > 0 {
			if m.LogScrollOffset > 0 {
				return m, m.charTickCmd()
			}
			runes := []rune(m.activeAction)
			step := m.charsPerTick()
			if len(m.pendingActions) > 3 {
				step *= 4
			} else if len(m.pendingActions) > 1 {
				step *= 2
			}
			if m.Unfocused {
				step = len(runes)
				if a := m.activeDiceAnimator; a != nil {
					a.Finish()
					if a.TargetLineIdx >= 0 && a.TargetLineIdx < len(m.LogMessages) {
						m.LogMessages[a.TargetLineIdx] = a.Render()
					}
					m.activeDiceAnimator = nil
				}
			}

			if m.activeCharIdx+step <= len(runes) {
				m.activeCharIdx += step
				return m, m.charTickCmd()
			}
			m.activeCharIdx = len(runes)

			// Pause printing next line while dice are actively rolling
			if m.activeDiceAnimator != nil && !m.activeDiceAnimator.IsFinished() {
				return m, m.charTickCmd()
			}

			if len(m.pendingActions) > 0 {
				if len(m.pendingActions) > 5 {
					for len(m.pendingActions) > 2 {
						flushMsg := m.pendingActions[0]
						m.pendingActions = m.pendingActions[1:]
						m.LogMessages = append(m.LogMessages, flushMsg)
					}
				}

				nextMsg := m.pendingActions[0]
				m.pendingActions = m.pendingActions[1:]
				m.LogMessages = append(m.LogMessages, nextMsg)
				m.activeAction = nextMsg
				m.activeCharIdx = 1
				if !isPacingDot(nextMsg) {
					m.clearAllHeroAnimations()
					m.triggerAnimationFromLog(nextMsg)
				}
				return m, m.charTickCmd()
			}

			m.isTyping = false
		}
		return m, nil

	case tickMsg:
		if !m.Paused && m.ProgressData.CurrentSecs < m.ProgressData.TotalSecs {
			if m.isTyping || (m.activeDiceAnimator != nil && !m.activeDiceAnimator.IsFinished()) {
				return m, tea.Tick(time.Second, func(t time.Time) tea.Msg {
					return tickMsg(t)
				})
			}

			m.ProgressData.CurrentSecs++
			m.AutoTickCounter++
			m.TurnTickSecs++

			var cmd tea.Cmd
			alarmSound := m.questAlarm
			if m.Resting() {
				alarmSound = m.restAlarm
				cmd = m.tickRest()
			} else if m.ProgressData.CurrentSecs >= m.ProgressData.TotalSecs {
				cmd = m.advanceDungeonCycle()
				m.TurnTickSecs = 0
			} else if m.TurnTickSecs < 3 {
				m.updatePacingDots()
			} else {
				m.updatePacingDots()
				cmd = m.advanceDungeonCycle()
				m.TurnTickSecs = 0
			}
			if m.AutoTickCounter%30 == 0 || m.ProgressData.CurrentSecs >= m.ProgressData.TotalSecs {
				m.saveCurrentState()
			}
			var alarmCmd tea.Cmd
			if m.ProgressData.CurrentSecs >= m.ProgressData.TotalSecs {
				alarmCmd = m.ringAlarm(alarmSound)
			}
			return m, tea.Batch(cmd, alarmCmd, m.tmuxCmd(), tea.Tick(time.Second, func(t time.Time) tea.Msg {
				return tickMsg(t)
			}))
		}
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg {
			return tickMsg(t)
		})

	case alarmDoneMsg:
		if m.alarm == msg.player {
			m.alarm = nil
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, m.quit()

		case "p", "esc":
			if m.LogScrollOffset > 0 {
				cmd := m.exitScrollMode()
				return m, cmd
			}
			m.Paused = true
			m.PauseMenu.Open()
			m.saveCurrentState()
			return m, nil

		case "k", "up":
			m.LogScrollOffset++

		case "j", "down":
			if m.LogScrollOffset > 0 {
				m.LogScrollOffset--
				if m.LogScrollOffset == 0 {
					cmd := m.exitScrollMode()
					return m, cmd
				}
			}

		case " ", "space":
			scrollCmd := m.exitScrollMode()
			if !m.Paused {
				if m.activeDiceAnimator != nil && !m.activeDiceAnimator.IsFinished() {
					targetIdx := m.activeDiceAnimator.TargetLineIdx
					m.activeDiceAnimator.Finish()
					if targetIdx >= 0 && targetIdx < len(m.LogMessages) {
						m.LogMessages[targetIdx] = m.activeDiceAnimator.Render()
					}
					m.activeDiceAnimator = nil
				}

				if m.isTyping {
					for len(m.pendingActions) > 0 {
						nextMsg := m.pendingActions[0]
						m.pendingActions = m.pendingActions[1:]
						m.LogMessages = append(m.LogMessages, nextMsg)
					}
					m.activeCharIdx = len([]rune(m.activeAction))
					m.isTyping = false
				} else if !m.Resting() { // a rest can't be hurried along
					m.TurnTickSecs = 3
					m.updatePacingDots()
					cmd := m.advanceDungeonCycle()
					m.TurnTickSecs = 0
					m.saveCurrentState()
					return m, tea.Batch(scrollCmd, cmd)
				}
			}
			return m, scrollCmd
		}
	}

	return m, nil
}

// quit saves the quest and exits the questing screen.
func (m *Model) quit() tea.Cmd {
	m.saveCurrentState()
	m.StopAlarm()
	m.RestoreTmuxWindow()
	m.Quitted = true
	return tea.Batch(tea.ClearScreen, tea.Quit)
}

// restart sends the party back to the dungeon entrance with a fresh focus
// timer, unpaused. Heroes, coins and loot keep their current state.
func (m *Model) restart() tea.Cmd {
	m.Paused = false
	secs := m.ProgressData.TotalSecs
	if m.Resting() || m.restOver {
		secs = m.timers.Work() // the clock holds the length of the rest
	}
	m.restOver = false
	m.floor = app.FloorSpoils{}
	m.resetClock(secs)
	m.CurrentRoom = 1
	m.DungeonState = "Entering"
	m.TurnPhase = "hero"
	m.ActiveHeroIdx = 0
	m.ActiveMonsters = nil
	m.TurnQueue = nil
	m.CurrentTurnIdx = 0
	m.StepPhase = 0
	m.TurnCycleState = dungeon.TurnCycleState{}
	m.activeDiceAnimator = nil
	m.LogScrollOffset = 0
	m.pendingActions = nil
	m.isTyping = false
	for i := range m.Heroes {
		m.Heroes[i].IsActive = false
	}
	dungeon.EndCombat(m.partyHeroes)
	m.refreshStatusBadges()
	m.clearAllHeroAnimations()
	cmd := m.appendActionLog(fmt.Sprintf("🔄 The Party regroups and re-enters %s...", m.ProgressData.Destination))
	m.saveCurrentState()
	return cmd
}

// resetClock starts a new timer of the given length.
func (m *Model) resetClock(secs int) {
	m.ProgressData.CurrentSecs = 0
	m.ProgressData.TotalSecs = secs
	m.AutoTickCounter = 0
	m.TurnTickSecs = 0
}

// tmuxCmd returns a command that renames the tmux window to the quest clock.
// It runs off the UI loop so a slow tmux server never stalls rendering, and
// only fires while the clock is running (or has just finished).
func (m Model) tmuxCmd() tea.Cmd {
	if !m.tmux.IsActive() || m.Paused {
		return nil
	}
	name := tmux.FormatQuestClock(m.ProgressData.CurrentSecs, m.ProgressData.TotalSecs, m.tmuxProgressBar, m.tmuxInverted)
	adapter := m.tmux
	return func() tea.Msg {
		_ = adapter.RenameWindow(name)
		return nil
	}
}

// startAlarm is replaced in tests so they stay silent.
var startAlarm = alarm.Start

// alarmDoneMsg reports that an alarm finished playing on its own.
type alarmDoneMsg struct{ player *alarm.Player }

// ringAlarm plays sound if alarms are on, and returns a command that reports
// when it finishes.
func (m *Model) ringAlarm(sound string) tea.Cmd {
	if !m.alarmEnabled {
		return nil
	}
	m.StopAlarm()
	p := startAlarm(sound)
	m.alarm = p
	return func() tea.Msg {
		<-p.Done()
		return alarmDoneMsg{player: p}
	}
}

// AlarmRinging reports whether an alarm is playing.
func (m Model) AlarmRinging() bool { return m.alarm != nil }

// StopAlarm silences the alarm if one is playing.
func (m *Model) StopAlarm() {
	m.alarm.Stop()
	m.alarm = nil
}

// RestoreTmuxWindow resets the tmux window name to its original value.
func (m Model) RestoreTmuxWindow() {
	if m.tmux.IsActive() {
		_ = m.tmux.Restore()
	}
}

func (m *Model) updatePacingDots() {
	if len(m.LogMessages) == 0 {
		m.LogMessages = append(m.LogMessages, ". ")
		return
	}

	lastIdx := len(m.LogMessages) - 1
	lastMsg := m.LogMessages[lastIdx]

	dotContent := ". "
	if m.TurnTickSecs == 2 {
		dotContent = ". . "
	} else if m.TurnTickSecs >= 3 {
		dotContent = ". . . "
	}

	if lastMsg == ". " || lastMsg == ". . " || lastMsg == ". . . " {
		m.LogMessages[lastIdx] = dotContent
	} else {
		m.LogMessages = append(m.LogMessages, dotContent)
	}
}

func isPacingDot(msg string) bool {
	trimmed := strings.TrimSpace(msg)
	return trimmed == "." || trimmed == ". ." || trimmed == ". . ."
}

// refreshStatusBadges copies the party's status effects onto the hero cards.
func (m *Model) refreshStatusBadges() {
	for i, h := range m.partyHeroes {
		if i < len(m.Heroes) {
			m.Heroes[i].Effects = sacred_texts.StatusBadges(h.Statuses)
		}
	}
}

func (m *Model) clearAllHeroAnimations() {
	for i := range m.Heroes {
		m.Heroes[i].AnimState = ui.HeroAnimationState{Type: ui.AnimNone}
	}
}

func (m *Model) triggerHeroAnimation(heroIdx int, state ui.HeroAnimationState) {
	if heroIdx >= 0 && heroIdx < len(m.Heroes) {
		m.Heroes[heroIdx].AnimState = state
	}
}

func (m *Model) triggerAnimationFromLog(log string) {
	if log == "" {
		return
	}

	cleanLog := log

	if strings.Contains(cleanLog, " hits ") {
		hitsIdx := strings.Index(cleanLog, " hits ")
		for i, h := range m.Heroes {
			if strings.Contains(cleanLog, h.Name) {
				heroNameIdx := strings.Index(cleanLog, h.Name)
				if heroNameIdx < hitsIdx {
					isCrit := strings.Contains(cleanLog, "CRITICAL")
					dmgText := extractDmgFromLog(cleanLog)
					if isCrit {
						dmgText += "!!!"
					} else {
						dmgText += "!"
					}
					m.triggerHeroAnimation(i, ui.HeroAnimationState{
						Type:       ui.AnimAttack,
						DamageText: dmgText,
						Icon:       icon.GetNerdFont(icon.KeyAttack),
						IsCrit:     isCrit,
					})
				} else {
					enemyIcon := extractEnemyIconFromLog(cleanLog)
					dmgText := extractDmgFromLog(cleanLog)
					m.triggerHeroAnimation(i, ui.HeroAnimationState{
						Type:       ui.AnimTakeDamage,
						DamageText: dmgText,
						Icon:       enemyIcon,
					})
				}
			}
		}
	} else if strings.Contains(cleanLog, " burns for ") {
		for i, h := range m.Heroes {
			if strings.Contains(cleanLog, h.Name) {
				m.triggerHeroAnimation(i, ui.HeroAnimationState{
					Type:       ui.AnimTakeDamage,
					DamageText: extractDmgFromLog(cleanLog),
					Icon:       icon.GetNerdFont(icon.KeyStatusOnFire),
				})
			}
		}
	} else if strings.Contains(cleanLog, "CRITICAL HIT!") || strings.Contains(cleanLog, "strikes for") {
		for i, h := range m.Heroes {
			if strings.Contains(cleanLog, h.Name) {
				dmgText := extractDmgFromLog(cleanLog) + "!!!"
				m.triggerHeroAnimation(i, ui.HeroAnimationState{
					Type:       ui.AnimAttack,
					DamageText: dmgText,
					Icon:       icon.GetNerdFont(icon.KeyAttack),
					IsCrit:     true,
				})
			}
		}
	} else if strings.Contains(cleanLog, "blocks") {
		for i, h := range m.Heroes {
			if strings.Contains(cleanLog, h.Name) {
				m.triggerHeroAnimation(i, ui.HeroAnimationState{
					Type:       ui.AnimBlock,
					DamageText: "0",
					Icon:       icon.GetNerdFont(icon.KeyBlock),
				})
			}
		}
	} else if strings.Contains(cleanLog, "dodges") {
		for i, h := range m.Heroes {
			if strings.Contains(cleanLog, h.Name) {
				m.triggerHeroAnimation(i, ui.HeroAnimationState{
					Type:             ui.AnimDodge,
					DamageText:       "0",
					Icon:             icon.GetNerdFont(icon.KeyDodge),
					HorizontalOffset: 1,
				})
			}
		}
	}
}

func extractDmgFromLog(log string) string {
	for _, word := range strings.Fields(log) {
		trimmed := strings.Trim(word, "!,.")
		if len(trimmed) > 0 && trimmed[0] >= '0' && trimmed[0] <= '9' {
			return trimmed
		}
	}
	return "1"
}

func extractEnemyIconFromLog(log string) string {
	words := strings.Fields(log)
	for _, w := range words {
		for _, r := range w {
			if r > 127 && r != '⚔' && r != '🛡' && r != '⚡' && r != '💥' {
				return string(r)
			}
		}
	}
	return "👾"
}

func (m *Model) exitScrollMode() tea.Cmd {
	m.LogScrollOffset = 0
	if len(m.pendingActions) > 0 {
		if m.CharDelay <= 0 {
			m.LogMessages = append(m.LogMessages, m.pendingActions...)
			m.pendingActions = nil
			m.isTyping = false
			return nil
		}
		if !m.isTyping {
			nextMsg := m.pendingActions[0]
			m.pendingActions = m.pendingActions[1:]
			m.LogMessages = append(m.LogMessages, nextMsg)
			m.activeAction = nextMsg
			m.activeCharIdx = 1
			m.isTyping = true
			if !isPacingDot(nextMsg) {
				m.clearAllHeroAnimations()
				m.triggerAnimationFromLog(nextMsg)
			}
			return m.charTickCmd()
		}
	}
	return nil
}

// typingFrame is the shortest time between typewriter redraws. Each redraw
// re-renders the whole screen, so a short CharDelay types several characters
// per tick instead of redrawing once per character.
const typingFrame = 50 * time.Millisecond

// charsPerTick is how many characters the typewriter adds on each tick:
// enough that ticks are at least typingFrame apart.
func (m Model) charsPerTick() int {
	d := time.Duration(m.CharDelay) * time.Millisecond
	if d <= 0 {
		return 1
	}
	return max(1, int((typingFrame+d-1)/d))
}

// charTickCmd schedules the next typewriter tick. Ticks are CharDelay per
// character apart, so the typing speed matches CharDelay.
func (m Model) charTickCmd() tea.Cmd {
	interval := time.Duration(m.CharDelay*m.charsPerTick()) * time.Millisecond
	return tea.Tick(interval, func(time.Time) tea.Msg {
		return charTickMsg{}
	})
}

func (m *Model) appendActionLog(msg string) tea.Cmd {
	if !isPacingDot(msg) {
		m.clearAllHeroAnimations()
		m.triggerAnimationFromLog(msg)
	}

	if m.LogScrollOffset > 0 {
		m.pendingActions = append(m.pendingActions, msg)
		return nil
	}

	if m.CharDelay <= 0 {
		m.LogMessages = append(m.LogMessages, msg)
		m.activeAction = msg
		m.activeCharIdx = len([]rune(msg))
		m.isTyping = false
		return nil
	}

	if !m.isTyping {
		m.LogMessages = append(m.LogMessages, msg)
		m.activeAction = msg
		m.activeCharIdx = 1
		m.isTyping = true
		return m.charTickCmd()
	}

	m.pendingActions = append(m.pendingActions, msg)
	return nil
}

// typedPrefix returns the first n runes of s, extended to the end of the
// character they stop in. Half an emoji can be a different width on screen
// than measured (🖐 without its variation selector), which wraps the line and
// shifts everything drawn below it.
func typedPrefix(s string, n int) string {
	g := uniseg.NewGraphemes(s)
	end := 0
	for n > 0 && g.Next() {
		n -= len(g.Runes())
		_, end = g.Positions()
	}
	return s[:end]
}

func (m Model) displayLogMessages() []string {
	if len(m.LogMessages) == 0 {
		return m.LogMessages
	}

	display := make([]string, len(m.LogMessages))
	copy(display, m.LogMessages)

	if m.isTyping {
		display[len(display)-1] = typedPrefix(m.activeAction, m.activeCharIdx)
	}

	if m.activeDiceAnimator != nil {
		targetIdx := m.activeDiceAnimator.TargetLineIdx
		if targetIdx >= 0 && targetIdx < len(display) {
			display[targetIdx] = m.activeDiceAnimator.Render()
		}
	}

	return display
}

func (m *Model) advanceDungeonCycle() tea.Cmd {
	var cmds []tea.Cmd
	// A defeated party has nothing left to do: the state was saved when the
	// party fell, so skip the rebuild and DB rewrite on every later turn.
	if m.DungeonState == "Defeat" {
		return nil
	}
	if m.ProgressData.CurrentSecs >= m.ProgressData.TotalSecs {
		return m.endChapter()
	}

	switch m.DungeonState {
	case "Entering":
		m.DungeonState = "InRoom"
		cmds = append(cmds, m.appendActionLog(fmt.Sprintf("🗺️ The Party enters Room #%d...", m.CurrentRoom)))

	case "InRoom":
		crBudget := (m.CurrentRoom / 2) + 1
		maxHeroLevel := 1
		for _, h := range m.partyHeroes {
			if !h.IsDead && h.Level > maxHeroLevel {
				maxHeroLevel = h.Level
			}
		}
		maxCR := maxHeroLevel
		m.ActiveMonsters = sacred_texts.GenerateMonstersForRoom(m.ProgressData.Terrain, crBudget, m.rng, maxCR)

		if len(m.ActiveMonsters) == 0 {
			m.DungeonState = "Victory"
			m.TurnPhase = "hero"
			return tea.Batch(cmds...)
		}
		var names []string
		for _, mon := range m.ActiveMonsters {
			names = append(names, fmt.Sprintf("%s %s", mon.Icon, mon.Name))
		}
		cmds = append(cmds, m.appendActionLog(fmt.Sprintf("⚔️ Room #%d: Encountered %s!", m.CurrentRoom, strings.Join(names, ", "))))
		m.DungeonState = "Fighting"
		m.TurnPhase = "hero"
		m.ActiveHeroIdx = 0

	case "Fighting":
		if len(m.ActiveMonsters) == 0 {
			m.DungeonState = "Victory"
			m.TurnPhase = "hero"
			return tea.Batch(cmds...)
		}

		if len(m.TurnQueue) == 0 || m.CurrentTurnIdx >= len(m.TurnQueue) {
			m.TurnQueue = dungeon.BuildTurn(m.partyHeroes, m.ActiveMonsters, m.rng)
			m.CurrentTurnIdx = 0

			if len(m.TurnQueue) == 0 {
				if !dungeon.HasLivingHeroes(m.partyHeroes) {
					m.DungeonState = "Defeat"
					cmds = append(cmds, m.appendActionLog("💀 THE PARTY HAS BEEN DEFEATED! All heroes have fallen."))
				} else {
					m.DungeonState = "Victory"
				}
				return tea.Batch(cmds...)
			}
		}

		before := m.ActiveMonsters
		res := dungeon.ExecuteCombatTurnCycle(&m.TurnQueue, &m.CurrentTurnIdx, &m.StepPhase, &m.TurnCycleState, m.partyHeroes, &m.ActiveMonsters, m.rng)
		m.recordFelled(before)
		if res.ActiveHeroIdx >= 0 {
			for i := range m.Heroes {
				m.Heroes[i].IsActive = (i == res.ActiveHeroIdx)
			}
			m.ActiveHeroIdx = res.ActiveHeroIdx
		}
		if res.DungeonState != "" {
			m.DungeonState = res.DungeonState
		}
		for _, log := range res.ActionLogs {
			cmd := m.appendActionLog(log)
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
			if strings.Contains(log, "rolls") {
				var diceTargets []int
				if m.TurnCycleState.AtkD1 > 0 && m.TurnCycleState.AtkD2 > 0 {
					diceTargets = []int{m.TurnCycleState.AtkD1, m.TurnCycleState.AtkD2}
				} else if m.TurnCycleState.DefD > 0 {
					diceTargets = []int{m.TurnCycleState.DefD}
				}
				if len(diceTargets) > 0 {
					targetIdx := len(m.LogMessages) - 1
					if targetIdx < 0 {
						targetIdx = 0
					}
					m.activeDiceAnimator = dice_animation.NewLineAnimator(log, diceTargets, targetIdx, m.rng)
					interval := m.activeDiceAnimator.FrameInterval()
					cmds = append(cmds, tea.Tick(interval, func(t time.Time) tea.Msg {
						return diceTickMsg{}
					}))
				}
			}
		}

	case "Victory":
		dungeon.EndCombat(m.partyHeroes)
		gold := m.rng.Intn(15)
		loot := m.rng.Intn(2)
		xp := 1

		m.Supplies.Coins += gold
		m.Supplies.Loot += loot
		m.floor.Coins += gold
		m.floor.Loot += loot

		for i := range m.partyHeroes {
			if !m.partyHeroes[i].IsDead && m.partyHeroes[i].HP > 0 {
				m.partyHeroes[i].XP += xp

				if m.partyHeroes[i].XP >= m.partyHeroes[i].Level*m.partyHeroes[i].Level*100 {
					m.partyHeroes[i].Level++
					m.partyHeroes[i].MaxHP += 2
					m.partyHeroes[i].HP = m.partyHeroes[i].MaxHP
					cmds = append(cmds, m.appendActionLog(fmt.Sprintf("🌟 %s LEVELED UP to Level %d!", m.partyHeroes[i].Name, m.partyHeroes[i].Level)))
				}
			}
		}

		cmds = append(cmds, m.appendActionLog(fmt.Sprintf("✨ Room #%d Cleared!", m.CurrentRoom)))

		cmds = append(cmds, m.appendActionLog(fmt.Sprintf("🎁 Party gains +%d Gold, +%d XP, and +%d Loot!", gold, xp, loot)))
		m.CurrentRoom++
		m.DungeonState = "Entering"
		m.TurnPhase = "hero"
		m.saveCurrentState()
	}

	m.trimLog()
	m.refreshHeroCards()
	if m.DungeonState == "Defeat" {
		// Party just fell this turn; persist once.
		m.saveCurrentState()
	}
	return tea.Batch(cmds...)
}

// trimLog keeps the log size bounded.
func (m *Model) trimLog() {
	if len(m.LogMessages) > maxLogLines {
		trim := len(m.LogMessages) - maxLogLines
		m.LogMessages = m.LogMessages[trim:]
		m.logsDropped += trim
	}
}

// refreshHeroCards copies the party's health, level and status to the UI cards.
func (m *Model) refreshHeroCards() {
	var totalCurrentHP, totalMaxHP int
	for i, h := range m.partyHeroes {
		totalCurrentHP += h.HP
		totalMaxHP += h.MaxHP
		if i < len(m.Heroes) {
			m.Heroes[i].HP = h.HP
			m.Heroes[i].MaxHP = h.MaxHP
			m.Heroes[i].Level = h.Level
			m.Heroes[i].Status = h.Status
			m.Heroes[i].IsDead = h.IsDead || h.HP <= 0
		}
	}
	m.refreshStatusBadges()
	m.Supplies.CurrentHP = totalCurrentHP
	m.Supplies.MaxHP = totalMaxHP
}

func (m *Model) saveCurrentState() {
	if m.DBPath == "" {
		return
	}

	db, err := app.InitDB(m.DBPath)
	if err != nil {
		return
	}

	status := "Active"
	if m.DungeonState == "Completed" {
		status = "Completed"
	} else if m.DungeonState == "Defeat" {
		status = "Failed"
	}

	quest := app.Quest{
		Title:        m.ProgressData.Destination,
		Biome:        m.ProgressData.Terrain,
		ElapsedSecs:  m.ProgressData.CurrentSecs,
		TotalSecs:    m.ProgressData.TotalSecs,
		CurrentRoom:  m.CurrentRoom,
		DungeonState: m.DungeonState,
		Status:       status,
		Floor:        m.floor,
		Rest:         m.rest,
	}
	quest.ID = m.QuestID

	savedQuest, err := app.SaveActiveQuest(db, quest)
	if err == nil && savedQuest.ID != 0 {
		m.QuestID = savedQuest.ID
	}

	// Only write what questing changes. Supplies (food, potions, bombs, rope,
	// shovels, spare parts) are not consumed in the dungeon yet, so they are
	// left alone; add them here once questing uses them up.
	if m.PartyID != 0 {
		_ = app.SavePartyLoot(db, m.PartyID, m.Supplies.Coins, m.Supplies.Loot)
		// Writes combat columns only, skips heroes changed since load, refreshes party size.
		_ = app.SavePartyHeroes(db, m.PartyID, m.partyHeroes)
	}

	if m.GameStateID != 0 {
		rows, err := app.SyncGameLogs(db, m.GameStateID, m.savedLogs, m.logsDropped, m.LogMessages)
		if err == nil {
			m.savedLogs = rows
			m.logsDropped = 0
		}
	}
}

// HelpKeys lists every keybinding while questing, shown in the "?" popup.
func (m Model) HelpKeys() []key.Binding {
	if m.ChapterEnded() && m.showSummary {
		return []key.Binding{
			help.Bind("enter/space", "continue"),
			help.Bind("p/esc", "pause menu"),
			help.Bind("q", "save & return to the hearth"),
		}
	}
	if m.ChapterEnded() {
		return []key.Binding{
			help.Bind("←/→ h/l", "select option"),
			help.Bind(fmt.Sprintf("1-%d", len(m.options())), "jump to option"),
			help.Bind("enter/space", "confirm option"),
			help.Bind("p/esc", "pause menu"),
			help.Bind("q", "save & return to the hearth"),
		}
	}
	space := "attack / step (skips animation)"
	if m.Resting() {
		space = "skip animation"
	}
	return []key.Binding{
		help.Bind("space", space),
		help.Bind("k/↑", "scroll log up"),
		help.Bind("j/↓", "scroll log down"),
		help.Bind("p/esc", "pause menu (esc exits log scroll)"),
		help.Bind("q", "save & return to the hearth"),
	}
}

func (m Model) View() string {
	base := m.view()
	if m.Quitted {
		return base
	}
	clock := fmt.Sprintf("%s / %s", formatClock(m.ProgressData.CurrentSecs), formatClock(m.ProgressData.TotalSecs))
	base = m.PauseMenu.WithTheme(m.Theme).WithSubtitle(clock).View(base, m.Width, m.Height)
	return m.Help.WithTheme(m.Theme).WithKeys(m.HelpKeys()...).View(base, m.Width, m.Height)
}

func formatClock(secs int) string {
	return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
}

func (m Model) view() string {
	if m.Quitted {
		return ""
	}

	if m.Responsive != nil && m.Width > 0 {
		m.Responsive.SetWidth(m.Width)
	}

	containerWidth := DefaultContainerWidth
	if m.Responsive != nil && m.Responsive.Width() > 0 {
		containerWidth = min(DefaultContainerWidth, m.Responsive.Width())
	}

	roomName := fmt.Sprintf("Room #%d", m.CurrentRoom)
	if m.Resting() {
		roomName = "Camp"
	}
	logComp := NewLogComponent(m.Theme, m.LogTitle, m.ProgressData.Destination, roomName, m.displayLogMessages(), containerWidth, m.Height, m.LogScrollOffset)
	topView := logComp.View()
	if m.ChapterEnded() {
		// Same size as the log, so the hero cards below stay in place.
		height := lipgloss.Height(topView)
		if m.showSummary && m.restOver {
			topView = NewRestSummary(m.Theme, m.rest, m.partyHeroes, m.ProgressData.TotalSecs, containerWidth, height).View()
		} else if m.showSummary {
			topView = NewFloorSummary(m.Theme, m.floor, containerWidth, height).View()
		} else {
			topView = NewChapterComponent(m.Theme, m.chapterHeading(), m.options(), m.chapterIdx, containerWidth, height).View()
		}
	}
	heroCardsComp := NewHeroCardsComponent(m.Theme, m.Heroes, containerWidth, m.Responsive)
	suppliesComp := NewSuppliesComponent(m.Theme, m.Supplies, containerWidth, m.Responsive)
	progressComp := NewTimerComponent(m.Theme, m.ProgressData, containerWidth, m.Responsive)

	questSummary := progressComp.View()
	if m.AlarmRinging() {
		questSummary += "\n" + lipgloss.NewStyle().Foreground(m.Theme.TextHighlight).MarginTop(1).
			Render("🔔 press any key to silence")
	} else if m.ChapterEnded() {
		questSummary += "\n" + m.chapterHint()
	} else if helpView := m.Help.WithTheme(m.Theme).Hint(); helpView != "" {
		questSummary = questSummary + "\n" + helpView
	}

	qContainer := NewQuestContainerComponent(m.Theme, containerWidth, m.Responsive)
	content := qContainer.Render(
		topView,
		m.heroCards.View(heroCardsComp),
		m.supplies.View(suppliesComp),
		questSummary,
	)

	contentWithBottomMargin := content + "\n"
	if m.Width > 0 && m.Height > 0 {
		return ui.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Bottom, contentWithBottomMargin)
	}

	return "\n" + contentWithBottomMargin
}
