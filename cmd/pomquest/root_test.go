package main

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
)

func TestRootCommandHasVersion(t *testing.T) {
	cmd := newRootCmd()
	versionFlag := cmd.Flags().Lookup("version")
	if versionFlag == nil {
		t.Fatal("expected --version flag to be registered")
	}
	if versionFlag.Shorthand != "v" {
		t.Fatalf("expected shorthand -v, got %q", versionFlag.Shorthand)
	}
}

func TestRootCommandHasConfig(t *testing.T) {
	cmd := newRootCmd()
	configFlag := cmd.Flags().Lookup("config")
	if configFlag == nil {
		t.Fatal("expected --config flag to be registered")
	}
}

func TestResolvedVersion(t *testing.T) {
	ver := resolvedVersion()
	if ver == "" {
		t.Fatal("expected version to be non-empty")
	}
}

func TestAppModel_SettingsNavigation(t *testing.T) {
	cfg := domain.DefaultConfig()
	// Use a temp DB: never touch the user's real save from tests.
	app := newAppModelWithDB(cfg, filepath.Join(t.TempDir(), "settings_nav_test.db"))

	if app.state != screenDashboard {
		t.Fatalf("expected initial state screenDashboard, got %v", app.state)
	}

	// Move to ChoiceSettings (index 2) on dashboard
	for i := 0; i < 2; i++ {
		updated, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		app = updated.(appModel)
	}

	// Press Enter to navigate to Settings
	updated, _ := app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = updated.(appModel)

	if app.state != screenSettings {
		t.Fatalf("expected state screenSettings after selecting settings choice, got %v", app.state)
	}

	// Press Esc to exit settings and return to Dashboard
	updated, _ = app.Update(tea.KeyMsg{Type: tea.KeyEscape})
	app = updated.(appModel)

	if app.state != screenDashboard {
		t.Fatalf("expected state screenDashboard after quitting settings, got %v", app.state)
	}

	// Press 'j' on Dashboard — verify user remains on Dashboard and isn't bounced back into Settings
	updated, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	app = updated.(appModel)

	if app.state != screenDashboard {
		t.Fatalf("expected state to remain screenDashboard on keypress after returning, got %v", app.state)
	}
}

func TestAppModel_NewQuestFlow(t *testing.T) {
	cfg := domain.DefaultConfig()
	dbPath := filepath.Join(t.TempDir(), "new_quest_flow_test.db")

	appModelObj := newAppModelWithDB(cfg, dbPath)
	if appModelObj.state != screenDashboard {
		t.Fatalf("expected initial state screenDashboard, got %v", appModelObj.state)
	}

	// 1. New Quest with an empty party -> party screen with a full, recruited party
	updated, _ := appModelObj.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	appModelObj = updated.(appModel)
	if appModelObj.state != screenParty {
		t.Fatalf("expected state screenParty after New Quest, got %v", appModelObj.state)
	}
	if !appModelObj.party.QuestFlow {
		t.Fatalf("expected party screen in QuestFlow mode")
	}
	for i, h := range appModelObj.party.Heroes {
		if h.IsEmptySlot || h.IsDead {
			t.Fatalf("expected full party, slot %d is empty/dead: %+v", i, h)
		}
	}
	saved, _ := app.LoadActivePartyFromPath(dbPath)
	if !app.HasLivingPartyMembers(saved) {
		t.Fatalf("expected recruited heroes persisted to DB")
	}

	// 2. r -> reroll screen, esc -> back to party (still in quest flow)
	updated, _ = appModelObj.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	appModelObj = updated.(appModel)
	if appModelObj.state != screenReroll {
		t.Fatalf("expected state screenReroll after r, got %v", appModelObj.state)
	}
	updated, _ = appModelObj.Update(tea.KeyMsg{Type: tea.KeyEscape})
	appModelObj = updated.(appModel)
	if appModelObj.state != screenParty || !appModelObj.party.QuestFlow {
		t.Fatalf("expected back on quest-flow party screen, got state %v", appModelObj.state)
	}

	// 3. enter -> provisions
	updated, _ = appModelObj.Update(tea.KeyMsg{Type: tea.KeyEnter})
	appModelObj = updated.(appModel)
	if appModelObj.state != screenProvisions {
		t.Fatalf("expected state screenProvisions after confirming party, got %v", appModelObj.state)
	}

	// 4. Jump to purchase row (wraps from top) and set out with empty cart -> path
	updated, _ = appModelObj.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	appModelObj = updated.(appModel)
	updated, _ = appModelObj.Update(tea.KeyMsg{Type: tea.KeyEnter})
	appModelObj = updated.(appModel)
	if appModelObj.state != screenPath {
		t.Fatalf("expected state screenPath after setting out from provisions, got %v", appModelObj.state)
	}

	// 5. pick a path -> questing
	updated, _ = appModelObj.Update(tea.KeyMsg{Type: tea.KeyEnter})
	appModelObj = updated.(appModel)
	if appModelObj.state != screenQuesting {
		t.Fatalf("expected state screenQuesting after path selection, got %v", appModelObj.state)
	}
}

func TestAppModel_NewQuestFlow_QuitReturnsToDashboard(t *testing.T) {
	cfg := domain.DefaultConfig()
	dbPath := filepath.Join(t.TempDir(), "new_quest_quit_test.db")
	m := newAppModelWithDB(cfg, dbPath)

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m = updated.(appModel)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(appModel)
	if m.state != screenProvisions {
		t.Fatalf("expected screenProvisions, got %v", m.state)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	m = updated.(appModel)
	if m.state != screenDashboard {
		t.Fatalf("expected screenDashboard after leaving provisions, got %v", m.state)
	}
}

func TestAppModel_ContinueQuestNavigation(t *testing.T) {
	cfg := domain.DefaultConfig()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "continue_quest_nav_test.db")

	db, err := app.InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	hero := app.Hero{
		Creature: app.Creature{
			Noun:  app.Noun{Name: "Conan"},
			HP:    15,
			MaxHP: 15,
		},
		Class: "barbarian",
	}
	if err := app.ReplaceOrAddHeroInParty(db, 0, hero); err != nil {
		t.Fatalf("ReplaceOrAddHeroInParty failed: %v", err)
	}

	appObj := newAppModelWithDB(cfg, dbPath)

	// 1. Initial state: dashboard with "Quest! (Start Journey)"
	if appObj.dashboard.IsQuesting {
		t.Errorf("expected IsQuesting false initially")
	}

	// 2. Select Quest (1) -> party -> provisions -> path
	updated, _ := appObj.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	appObj = updated.(appModel)
	if appObj.state != screenParty {
		t.Fatalf("expected state screenParty, got %v", appObj.state)
	}
	updated, _ = appObj.Update(tea.KeyMsg{Type: tea.KeyEnter})
	appObj = updated.(appModel)
	updated, _ = appObj.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	appObj = updated.(appModel)
	updated, _ = appObj.Update(tea.KeyMsg{Type: tea.KeyEnter})
	appObj = updated.(appModel)
	if appObj.state != screenPath {
		t.Fatalf("expected state screenPath, got %v", appObj.state)
	}

	// 3. Select dungeon path -> enters questing
	updated, _ = appObj.Update(tea.KeyMsg{Type: tea.KeyEnter})
	appObj = updated.(appModel)
	if appObj.state != screenQuesting {
		t.Fatalf("expected state screenQuesting after path selection, got %v", appObj.state)
	}

	// 4. Advance questing several steps
	for i := 0; i < 4; i++ {
		updated, _ = appObj.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
		appObj = updated.(appModel)
	}
	savedRoom := appObj.questing.CurrentRoom
	savedDest := appObj.questing.ProgressData.Destination

	// 5. Press 'q' to quit questing and return to dashboard
	updated, _ = appObj.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	appObj = updated.(appModel)
	if appObj.state != screenDashboard {
		t.Fatalf("expected state screenDashboard after quitting questing, got %v", appObj.state)
	}

	// 6. Verify dashboard displays "Continue Quest!"
	if !appObj.dashboard.IsQuesting {
		t.Fatalf("expected dashboard IsQuesting to be true after leaving active quest")
	}
	if !strings.Contains(appObj.dashboard.Choices[0], "Continue Quest!") {
		t.Fatalf("expected choice 0 to be 'Continue Quest!', got %q", appObj.dashboard.Choices[0])
	}
	view := appObj.dashboard.View()
	if !strings.Contains(view, "Continue Quest!") {
		t.Fatalf("expected dashboard view to contain 'Continue Quest!', got:\n%s", view)
	}

	// 7. Select "1. Continue Quest!" -> should transition directly to screenQuesting
	updated, _ = appObj.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	appObj = updated.(appModel)
	if appObj.state != screenQuesting {
		t.Fatalf("expected state screenQuesting directly after selecting Continue Quest, got %v", appObj.state)
	}

	// 8. Verify quest picked up where previously left off
	if appObj.questing.CurrentRoom != savedRoom {
		t.Errorf("expected resumed room %d, got %d", savedRoom, appObj.questing.CurrentRoom)
	}
	if appObj.questing.ProgressData.Destination != savedDest {
		t.Errorf("expected resumed destination %q, got %q", savedDest, appObj.questing.ProgressData.Destination)
	}
	if len(appObj.questing.LogMessages) == 0 {
		t.Errorf("expected restored quest logs, got 0")
	}
}



func TestAppModel_FreezesViewWhileUnfocused(t *testing.T) {
	m := newAppModelWithDB(domain.DefaultConfig(), filepath.Join(t.TempDir(), "focus_test.db"))
	m.windowFocused = nil // outside tmux

	updated, _ := m.Update(tea.BlurMsg{})
	m = updated.(appModel)
	if m.focused || !m.questing.Unfocused {
		t.Fatal("expected blur to mark the app and questing screen unfocused")
	}
	frozen := m.View()

	// A key moves the dashboard cursor, but the frame must not change.
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = updated.(appModel)
	if m.View() != frozen {
		t.Fatal("expected view to stay frozen while unfocused")
	}

	updated, cmd := m.Update(tea.FocusMsg{})
	m = updated.(appModel)
	if !m.focused || m.questing.Unfocused {
		t.Fatal("expected focus to mark the app focused")
	}
	if cmd == nil {
		t.Fatal("expected focus to clear the screen for a full repaint")
	}
	if m.View() != m.render() {
		t.Fatal("expected focus to render the current state")
	}
	if m.View() == frozen {
		t.Fatal("expected the redraw to show the cursor moved while unfocused")
	}
}

func TestAppModel_TmuxWindowFocusKeepsRendering(t *testing.T) {
	m := newAppModelWithDB(domain.DefaultConfig(), filepath.Join(t.TempDir(), "tmux_focus_test.db"))
	windowShown := true
	m.windowFocused = func() (bool, error) { return windowShown, nil }

	// The pane blurs, but its window is still shown: keep rendering.
	updated, cmd := m.Update(tea.BlurMsg{})
	m = updated.(appModel)
	if cmd == nil {
		t.Fatal("expected blur inside tmux to poll the window focus")
	}
	updated, next := m.Update(cmd())
	m = updated.(appModel)
	if !m.focused {
		t.Fatal("expected the app to stay focused while its tmux window is shown")
	}
	if next == nil {
		t.Fatal("expected polling to continue while the pane is unfocused")
	}

	// The window is switched away: freeze.
	windowShown = false
	updated, _ = m.Update(m.pollWindowFocus(0)())
	m = updated.(appModel)
	if m.focused || m.frozenView == "" {
		t.Fatal("expected the frame to freeze once the window is hidden")
	}

	// The pane regains focus: polls from before are ignored.
	stale := m.pollWindowFocus(0)
	updated, _ = m.Update(tea.FocusMsg{})
	m = updated.(appModel)
	updated, _ = m.Update(stale())
	m = updated.(appModel)
	if !m.focused {
		t.Fatal("expected a stale poll not to unfocus the app")
	}
}

func TestAppModel_AlarmChosenInSettingsReachesQuest(t *testing.T) {
	cfg := domain.DefaultConfig()
	cfg.QuestAlarm = "/old.mp3"
	am := newAppModelWithDB(cfg, filepath.Join(t.TempDir(), "alarm.db"))
	saved := map[string]string{}
	am.saveSetting = func(key, value string) error {
		saved[key] = value
		return nil
	}

	press := func(r rune) {
		updated, cmd := am.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		am = updated.(appModel)
		if cmd != nil {
			updated, _ = am.Update(cmd())
			am = updated.(appModel)
		}
	}
	press('3') // settings
	press('2') // quest alarm
	press('x') // terminal bell
	if am.state != screenSettings || am.cfg.QuestAlarm != "" {
		t.Fatalf("state %v, quest alarm %q", am.state, am.cfg.QuestAlarm)
	}
	if v, ok := saved["quest_alarm"]; !ok || v != "" {
		t.Fatalf("expected the choice to be saved, got %v", saved)
	}
}

func TestRootCommandRejectsBadTime(t *testing.T) {
	cmd := newRootCmd()
	cmd.SetArgs([]string{"-t", "5x"})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), `invalid time "5x"`) {
		t.Fatalf("expected an invalid time error, got %v", err)
	}
}

func TestAppModel_TimeFlagSetsNewQuestLength(t *testing.T) {
	cfg := domain.DefaultConfig()
	cfg.Timers.WorkSecs = 5
	m := newAppModelWithDB(cfg, filepath.Join(t.TempDir(), "time_flag.db"))
	// new quest -> party -> provisions -> purchase row -> path -> questing
	for _, k := range []string{"1", "enter", "k", "enter", "enter"} {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		if k == "enter" {
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		}
		updated, _ := m.Update(msg)
		m = updated.(appModel)
	}
	if m.state != screenQuesting || m.questing.ProgressData.TotalSecs != 5 {
		t.Fatalf("state %v, total %ds; want questing with 5s", m.state, m.questing.ProgressData.TotalSecs)
	}
}

func TestAppModel_AbandonQuest(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "abandon_quest_test.db")
	hero := app.Hero{
		Creature: app.Creature{Noun: app.Noun{Name: "Gimli"}, HP: 10, MaxHP: 10},
		Class:    "barbarian",
	}
	if err := app.SaveRecruitedHeroToPath(dbPath, 0, hero); err != nil {
		t.Fatal(err)
	}
	if _, err := app.SaveActiveQuestToPath(dbPath, app.Quest{Title: "The Sunken Tomb", Status: "Active", DungeonState: "InRoom"}); err != nil {
		t.Fatal(err)
	}

	m := newAppModelWithDB(domain.DefaultConfig(), dbPath)
	press := func(msg tea.KeyMsg) {
		t.Helper()
		updated, _ := m.Update(msg)
		m = updated.(appModel)
	}
	runeKey := func(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }

	// Declining (n, esc, or enter on the default answer) keeps the quest.
	for _, no := range []tea.KeyMsg{runeKey('n'), {Type: tea.KeyEscape}, {Type: tea.KeyEnter}} {
		press(runeKey('4'))
		if !strings.Contains(m.View(), "Abandon Quest?") {
			t.Fatalf("expected confirmation dialog, got:\n%s", m.View())
		}
		press(no)
		if strings.Contains(m.View(), "Abandon Quest?") || !m.dashboard.IsQuesting || m.state != screenDashboard {
			t.Fatalf("%q: expected dialog closed and quest kept", no.String())
		}
	}

	press(runeKey('4'))
	press(runeKey('y'))
	if m.state != screenDashboard || m.dashboard.IsQuesting {
		t.Fatalf("expected dashboard without a quest, state=%v questing=%v", m.state, m.dashboard.IsQuesting)
	}
	if view := m.View(); !strings.Contains(view, "New Quest!") || !strings.Contains(view, "Quest abandoned.") {
		t.Errorf("expected New Quest option and notice, got:\n%s", view)
	}

	state, err := app.LoadActiveGameStateFromPath(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if state.CurrentQuest == nil || state.CurrentQuest.Status != "Abandoned" {
		t.Errorf("expected saved quest to be Abandoned, got %+v", state.CurrentQuest)
	}
	party, _ := app.LoadActivePartyFromPath(dbPath)
	if !app.HasLivingPartyMembers(party) {
		t.Error("expected the party to survive abandoning a quest")
	}
}

func TestTrimLineEnds(t *testing.T) {
	if got, want := trimLineEnds("  a b  \n   \nc"), "  a b\n\nc"; got != want {
		t.Errorf("trimLineEnds = %q, want %q", got, want)
	}
}
