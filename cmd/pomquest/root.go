package main

import (
	"fmt"
	"math/rand"
	"os"
	"runtime/debug"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/pomquest/internal/adapters/mouse"
	"github.com/pomquest/internal/adapters/tmux"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/config"
	"github.com/pomquest/internal/domain"
	pkg "github.com/pomquest/internal/package"
	"github.com/pomquest/internal/sacred_texts"
	"github.com/pomquest/internal/screens/dashboard"
	"github.com/pomquest/internal/screens/hoard"
	"github.com/pomquest/internal/screens/party"
	"github.com/pomquest/internal/screens/path"
	"github.com/pomquest/internal/screens/provisions"
	"github.com/pomquest/internal/screens/questing"
	"github.com/pomquest/internal/screens/reroll"
	"github.com/pomquest/internal/screens/settings"
)

// Metadata loaded from package.toml at build time
var (
	version = pkg.Version()
	name    = pkg.Name()
	short   = pkg.Short()
)

type rootOptions struct {
	configPath  string
	showVersion bool
	times       string
}

var rootCmd = newRootCmd()

// Execute is the CLI entrypoint.
func Execute() error {
	return rootCmd.Execute()
}

func newRootCmd() *cobra.Command {
	opts := &rootOptions{}
	cmd := &cobra.Command{
		Use:   name,
		Short: short,
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.showVersion {
				ver := resolvedVersion()
				cmd.Printf("%s\n", ver)
				return nil
			}
			var timers domain.Timers
			if cmd.Flags().Changed("time") {
				var err error
				if timers, err = domain.ParseTimers(opts.times); err != nil {
					return fmt.Errorf("--time: %w", err)
				}
			}
			return runInteractive(cmd, opts, timers)
		},
	}

	cmd.Flags().StringVarP(&opts.configPath, "config", "c", "", "config file path")
	cmd.Flags().BoolVarP(&opts.showVersion, "version", "v", false, "print version information")
	cmd.Flags().StringVarP(&opts.times, "time", "t", "", "timer lengths for testing: work,rest,long rest in minutes, or seconds with an s suffix (e.g. 5s,3s,10)")

	cmd.AddCommand(newConfigCmd())
	cmd.AddCommand(newCompletionCmd())

	return cmd
}

func resolvedVersion() string {
	ver := version
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ver
	}
	if ver == "dev" && strings.TrimSpace(info.Main.Version) != "" && info.Main.Version != "(devel)" {
		ver = info.Main.Version
	}
	return ver
}

func runInteractive(cmd *cobra.Command, opts *rootOptions, timers domain.Timers) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	manager := config.NewManager(cwd)
	var cfg domain.Config
	if opts.configPath != "" {
		cfg, err = manager.LoadWithOverride(opts.configPath)
	} else {
		cfg, err = manager.Load()
	}
	if err != nil {
		cfg = domain.DefaultConfig()
	}
	cfg.Timers = timers

	lock, err := app.AcquireInstanceLock(app.DefaultDBPath())
	if err != nil {
		return err
	}
	defer func() { _ = lock.Release() }()
	// Closing the last connection checkpoints the WAL and removes it.
	defer app.CloseAllDBs()

	mouse.InitManager()
	model := newAppModel(cfg)
	model.saveSetting = func(key, value string) error {
		return manager.SaveString(opts.configPath, key, value)
	}
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion(), tea.WithReportFocus(), tea.WithoutSignalHandler())
	finalModel, err := p.Run()
	if err != nil {
		return fmt.Errorf("failed to run application: %w", err)
	}

	if app, ok := finalModel.(appModel); ok {
		app.questing.StopAlarm()
		app.questing.RestoreTmuxWindow()
		if app.exitMessage != "" {
			fmt.Println(app.exitMessage)
		}
	}

	return nil
}

type screenState int

const (
	screenDashboard screenState = iota
	screenQuesting
	screenParty
	screenReroll
	screenHoard
	screenSettings
	screenProvisions
	screenPath
)

type appModel struct {
	cfg domain.Config
	// saveSetting writes a setting to the config file. nil keeps changes in
	// memory only.
	saveSetting func(key, value string) error
	dbPath      string
	state       screenState
	dashboard   dashboard.Model
	questing    questing.Model
	party       party.Model
	reroll      reroll.Model
	hoard       hoard.Model
	settings    settings.Model
	provisions  provisions.Model
	path        path.Model
	width       int
	height      int
	exitMessage string
	// focused tracks terminal focus. While unfocused the screen is not
	// re-rendered: View returns frozenView, which the renderer skips as
	// unchanged.
	focused    bool
	frozenView string
	// windowFocused, set inside tmux, reports whether this tmux window is
	// shown in a focused terminal. tmux sends focus events per pane, so after
	// the pane blurs the window is polled until the pane gets focus back.
	windowFocused func() (bool, error)
	// focusGen invalidates in-flight window focus polls.
	focusGen int
}

// windowFocusMsg carries the result of a tmux window focus poll.
type windowFocusMsg struct {
	gen     int
	focused bool
}

// windowFocusPoll is how often the tmux window is checked while its pane is
// unfocused.
const windowFocusPoll = time.Second

func newAppModel(cfg domain.Config) appModel {
	return newAppModelWithDB(cfg, app.DefaultDBPath())
}

func newAppModelWithDB(cfg domain.Config, dbPath string) appModel {
	activeParty, _ := app.LoadActivePartyFromPath(dbPath)
	dbModel := dashboard.NewModelWithDBPath(cfg, dbPath)
	partyModel := party.NewModelFromParty(cfg, activeParty)

	m := appModel{
		cfg:        cfg,
		dbPath:     dbPath,
		state:      screenDashboard,
		dashboard:  dbModel,
		questing:   questing.NewModelWithDBPath(cfg, dbPath),
		party:      partyModel,
		reroll:     reroll.NewModel(cfg, 0),
		hoard:      hoard.NewModel(cfg),
		settings:   settings.NewModelWithDBPath(cfg, dbPath),
		provisions: provisions.NewModelWithDBPath(cfg, dbPath),
		path:       path.NewModelWithDBPath(cfg, dbPath),
		width:      80,
		height:     24,
		focused:    true,
	}
	if t := tmux.New(); t.IsActive() {
		m.windowFocused = t.WindowFocused
	}
	return m
}

func (m appModel) returnToDashboard() (tea.Model, tea.Cmd) {
	m.state = screenDashboard
	m.dashboard = dashboard.NewModelWithDBPath(m.cfg, m.dbPath)
	m.dashboard.SetDimensions(m.width, m.height)
	return m, tea.Batch(tea.ClearScreen, m.dashboard.Init())
}

// startNewQuestFlow begins the new quest flow: party -> provisions -> path -> questing.
// Empty and fallen party slots are filled with fresh recruits so the party
// always starts full; the player may then reroll any hero.
func (m appModel) startNewQuestFlow() (tea.Model, tea.Cmd) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	_, _ = sacred_texts.FillPartyToPath(m.dbPath, rng)

	activeParty, _ := app.LoadActivePartyFromPath(m.dbPath)
	m.state = screenParty
	m.party = party.NewModelFromParty(m.cfg, activeParty)
	m.party.QuestFlow = true
	m.party.SetDimensions(m.width, m.height)
	return m, m.party.Init()
}

func (m appModel) Init() tea.Cmd {
	return tea.Batch(m.dashboard.Init(), mouse.EnableMouseCmd())
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BlurMsg:
		m.focusGen++
		if m.windowFocused != nil {
			// The pane lost focus, but its window may still be on screen.
			return m, m.pollWindowFocus(0)
		}
		return m, m.setFocused(false)
	case tea.FocusMsg:
		m.focusGen++
		return m, m.setFocused(true)
	case windowFocusMsg:
		if msg.gen != m.focusGen {
			return m, nil
		}
		return m, tea.Batch(m.setFocused(msg.focused), m.pollWindowFocus(windowFocusPoll))
	}

	next, cmd := m.update(msg)
	if am, ok := next.(appModel); ok && !am.focused {
		if _, resized := msg.(tea.WindowSizeMsg); resized {
			am.frozenView = am.render()
		}
		return am, cmd
	}
	return next, cmd
}

// setFocused freezes the frame on losing focus and drops the frozen frame on
// regaining it, so the next View draws the current state. On regaining focus
// it clears the screen: the renderer only redraws lines that changed since its
// last frame, and after a long freeze the terminal may no longer show that
// frame (tmux redrawing the pane, emoji width mismatches), which leaves stale
// lines behind.
func (m *appModel) setFocused(focused bool) tea.Cmd {
	if focused == m.focused {
		return nil
	}
	m.focused = focused
	m.questing.Unfocused = !focused
	m.frozenView = ""
	if !focused {
		m.frozenView = m.render()
		return nil
	}
	return tea.ClearScreen
}

// pollWindowFocus checks, after delay, whether the tmux window is focused.
func (m appModel) pollWindowFocus(delay time.Duration) tea.Cmd {
	gen, check := m.focusGen, m.windowFocused
	poll := func() tea.Msg {
		ok, err := check()
		return windowFocusMsg{gen: gen, focused: err == nil && ok}
	}
	if delay <= 0 {
		return poll
	}
	return tea.Tick(delay, func(time.Time) tea.Msg { return poll() })
}

func (m appModel) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.dashboard.SetDimensions(msg.Width, msg.Height)
		m.questing.SetDimensions(msg.Width, msg.Height)
		m.party.SetDimensions(msg.Width, msg.Height)
		m.reroll.SetDimensions(msg.Width, msg.Height)
		m.hoard.SetDimensions(msg.Width, msg.Height)
		m.settings.SetDimensions(msg.Width, msg.Height)
		m.provisions.SetDimensions(msg.Width, msg.Height)
		m.path.SetDimensions(msg.Width, msg.Height)
	}

	switch m.state {
	case screenDashboard:
		newDb, cmd := m.dashboard.Update(msg)
		if dbModel, ok := newDb.(dashboard.Model); ok {
			m.dashboard = dbModel
			if dbModel.Selected >= 0 {
				switch dbModel.Selected {
				case dashboard.ChoiceQuest:
					if dbModel.IsQuesting {
						m.state = screenQuesting
						m.questing = questing.NewModelWithDBPath(m.cfg, m.dbPath)
						m.questing.Unfocused = !m.focused
						m.questing.SetDimensions(m.width, m.height)
						return m, m.questing.Init()
					}
					return m.startNewQuestFlow()
				case dashboard.ChoiceHoard:
					m.state = screenHoard
					m.hoard = hoard.NewModel(m.cfg)
					m.hoard.SetDimensions(m.width, m.height)
					return m, m.hoard.Init()
				case dashboard.ChoiceSettings:
					m.state = screenSettings
					m.settings = settings.NewModelWithDBPath(m.cfg, m.dbPath)
					m.settings.SaveSetting = m.saveSetting
					m.settings.SetDimensions(m.width, m.height)
					return m, m.settings.Init()
				case dashboard.ChoiceAbandonQuest:
					notice := "Quest abandoned."
					if err := app.AbandonActiveQuestToPath(m.dbPath); err != nil {
						notice = fmt.Sprintf("❌ Failed to abandon quest: %v", err)
					}
					next, cmd := m.returnToDashboard()
					if am, ok := next.(appModel); ok {
						am.dashboard.StatusNotice = notice
						next = am
					}
					return next, cmd
				case dashboard.ChoiceQuit:
					m.exitMessage = "Goodbye, Maia!"
					return m, tea.Quit
				}
			}
		}
		return m, cmd

	case screenPath:
		newP, cmd := m.path.Update(msg)
		if pModel, ok := newP.(path.Model); ok {
			m.path = pModel
			if pModel.Completed {
				m.state = screenQuesting
				m.questing = questing.NewModelWithDBPath(m.cfg, m.dbPath)
				m.questing.Unfocused = !m.focused
				m.questing.SetDimensions(m.width, m.height)
				return m, m.questing.Init()
			}
			if pModel.Quitted {
				return m.returnToDashboard()
			}
		}
		return m, cmd

	case screenQuesting:
		newQ, cmd := m.questing.Update(msg)
		if qModel, ok := newQ.(questing.Model); ok {
			m.questing = qModel
			if qModel.Quitted {
				return m.returnToDashboard()
			}
		}
		return m, cmd

	case screenParty:
		newP, cmd := m.party.Update(msg)
		if pModel, ok := newP.(party.Model); ok {
			m.party = pModel
			if pModel.NavToReroll {
				m.party.NavToReroll = false
				m.state = screenReroll
				m.reroll = reroll.NewModel(m.cfg, pModel.RerollTargetIndex)
				m.reroll.SetDimensions(m.width, m.height)
				return m, m.reroll.Init()
			}
			if pModel.Completed {
				m.party.Completed = false
				m.state = screenProvisions
				m.provisions = provisions.NewModelWithDBPath(m.cfg, m.dbPath)
				m.provisions.QuestFlow = pModel.QuestFlow
				m.provisions.SetDimensions(m.width, m.height)
				return m, m.provisions.Init()
			}
			if pModel.Quitted {
				return m.returnToDashboard()
			}
		}
		return m, cmd

	case screenReroll:
		newR, cmd := m.reroll.Update(msg)
		if rModel, ok := newR.(reroll.Model); ok {
			m.reroll = rModel
			if rModel.Completed {
				m.party.ReplaceHero(rModel.TargetHeroIdx, rModel.NewHero)
				h := app.Hero{
					Creature: app.Creature{
						Noun: app.Noun{
							Name: rModel.NewHero.Name,
							Icon: rModel.NewHero.Icon,
						},
						HP:     rModel.NewHero.HP,
						MaxHP:  rModel.NewHero.MaxHP,
						Attack: rModel.NewHero.Attack,
						Armor:  rModel.NewHero.Armor,
					},
					Class:  rModel.NewHero.Class,
					Level:  1,
					Status: "Healthy",
					Stats:  rModel.NewHero.Stats,
				}
				_ = app.SaveRecruitedHeroToPath(m.dbPath, rModel.TargetHeroIdx, h)
				m.state = screenParty
				m.party.SetDimensions(m.width, m.height)
				return m, m.party.Init()
			}
			if rModel.Quitted {
				m.state = screenParty
				m.party.SetDimensions(m.width, m.height)
				return m, m.party.Init()
			}
		}
		return m, cmd

	case screenHoard:
		newH, cmd := m.hoard.Update(msg)
		if hModel, ok := newH.(hoard.Model); ok {
			m.hoard = hModel
			if hModel.Quitted {
				return m.returnToDashboard()
			}
		}
		return m, cmd

	case screenSettings:
		newS, cmd := m.settings.Update(msg)
		if sModel, ok := newS.(settings.Model); ok {
			m.settings = sModel
			m.cfg.QuestAlarm = sModel.QuestAlarm
			m.cfg.RestAlarm = sModel.RestAlarm
			if sModel.Quitted {
				return m.returnToDashboard()
			}
		}
		return m, cmd

	case screenProvisions:
		newP, cmd := m.provisions.Update(msg)
		if pModel, ok := newP.(provisions.Model); ok {
			m.provisions = pModel
			if pModel.Completed {
				m.state = screenPath
				m.path = path.NewModelWithDBPath(m.cfg, m.dbPath)
				m.path.SetDimensions(m.width, m.height)
				return m, m.path.Init()
			}
			if pModel.Quitted {
				return m.returnToDashboard()
			}
		}
		return m, cmd
	}

	return m, nil
}

func (m appModel) View() string {
	if !m.focused && m.frozenView != "" {
		return m.frozenView
	}
	return m.render()
}

func (m appModel) render() string {
	var view string
	switch m.state {
	case screenDashboard:
		view = m.dashboard.View()
	case screenPath:
		view = m.path.View()
	case screenQuesting:
		view = m.questing.View()
	case screenParty:
		view = m.party.View()
	case screenReroll:
		view = m.reroll.View()
	case screenHoard:
		view = m.hoard.View()
	case screenSettings:
		view = m.settings.View()
	case screenProvisions:
		view = m.provisions.View()
	default:
		view = ""
	}
	return trimLineEnds(mouse.Scan(view))
}

// trimLineEnds drops the blank padding at the end of each line; the renderer
// erases the rest of the line itself. Lines padded to the full terminal width
// would wrap, pushing the lines below them down, whenever the terminal draws
// a character wider than it was measured.
func trimLineEnds(view string) string {
	lines := strings.Split(view, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}
