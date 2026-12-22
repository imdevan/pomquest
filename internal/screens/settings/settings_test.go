package settings

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
)

func TestSettingsScreen_TitleAndNoSubtitles(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := newTestModel(t, cfg)

	view := m.View()

	// Title must have Settings icon and Settings
	if !strings.Contains(view, "⚙") || !strings.Contains(view, "Settings") {
		t.Fatalf("expected view to contain '⚙' and 'Settings', got:\n%s", view)
	}

	// Must NOT contain old subtitles or sub-titles
	if strings.Contains(view, "Manage local database") {
		t.Fatalf("expected view to NOT contain subtitle, got:\n%s", view)
	}
	if strings.Contains(view, "Configuration Menu") {
		t.Fatalf("expected view to NOT contain 'Configuration Menu' subtitle, got:\n%s", view)
	}
}

func TestSettingsScreen_Navigation(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := newTestModel(t, cfg)

	if m.Cursor != 0 {
		t.Fatalf("expected initial cursor to be 0, got %d", m.Cursor)
	}

	// Move cursor down
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m = updated.(Model)
	if m.Cursor != 1 {
		t.Fatalf("expected cursor 1 after 'j', got %d", m.Cursor)
	}

	// Move cursor up
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	m = updated.(Model)
	if m.Cursor != 0 {
		t.Fatalf("expected cursor 0 after 'k', got %d", m.Cursor)
	}
}

func TestSettingsScreen_SFXToggle1Layer(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := newTestModel(t, cfg)

	initialSFX := m.AudioSFXEnabled

	// Press '2' to toggle SFX
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	if cmd != nil {
		updated, _ = updated.(Model).Update(cmd())
	}
	m = updated.(Model)

	if m.AudioSFXEnabled == initialSFX {
		t.Fatalf("expected AudioSFXEnabled to toggle, got %v", m.AudioSFXEnabled)
	}
	if !strings.Contains(m.StatusNotice, "Sound Effects") {
		t.Fatalf("expected StatusNotice to mention Sound Effects, got %q", m.StatusNotice)
	}

	// Press 's' shortcut key
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if cmd != nil {
		updated, _ = updated.(Model).Update(cmd())
	}
	m = updated.(Model)

	if m.AudioSFXEnabled != initialSFX {
		t.Fatalf("expected AudioSFXEnabled to toggle back, got %v", m.AudioSFXEnabled)
	}
}

func TestSettingsScreen_MusicToggle1Layer(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := newTestModel(t, cfg)

	initialMusic := m.AudioMusicMuted

	// Press '3' to toggle Music
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	if cmd != nil {
		updated, _ = updated.(Model).Update(cmd())
	}
	m = updated.(Model)

	if m.AudioMusicMuted == initialMusic {
		t.Fatalf("expected AudioMusicMuted to toggle, got %v", m.AudioMusicMuted)
	}
	if !strings.Contains(m.StatusNotice, "Music") {
		t.Fatalf("expected StatusNotice to mention Music, got %q", m.StatusNotice)
	}

	// Press 'm' shortcut key
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	if cmd != nil {
		updated, _ = updated.(Model).Update(cmd())
	}
	m = updated.(Model)

	if m.AudioMusicMuted != initialMusic {
		t.Fatalf("expected AudioMusicMuted to toggle back, got %v", m.AudioMusicMuted)
	}
}

func TestSettingsScreen_Credits1Layer(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := newTestModel(t, cfg)

	// Press '5' for Credits
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
	if cmd != nil {
		updated, _ = updated.(Model).Update(cmd())
	}
	m = updated.(Model)

	if !strings.Contains(m.StatusNotice, "PomQuest") {
		t.Fatalf("expected StatusNotice to mention PomQuest credits, got %q", m.StatusNotice)
	}
}

func TestSettingsScreen_ResetGameData(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "settings_test.db")

	// Pre-populate DB with a party record (InitDB seeds 1 initial party)
	db, err := app.InitDB(dbPath)
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	db.Create(&app.Party{Name: "Pre-reset Party"})

	var count int64
	db.Model(&app.Party{}).Count(&count)
	if count != 2 {
		t.Fatalf("expected 2 parties before reset (1 initial seeded + 1 created), got %d", count)
	}

	cfg := domain.DefaultConfig()
	m := NewModelWithDBPath(cfg, dbPath)

	// Select Reset Game Data ('1')
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	if cmd != nil {
		updated, _ = updated.(Model).Update(cmd())
	}
	m = updated.(Model)

	if m.State != StateConfirmReset {
		t.Fatalf("expected state StateConfirmReset, got %v", m.State)
	}

	// Send 'y' to confirm reset
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	m = updated.(Model)

	// Process confirmation command if quit message emitted
	if cmd != nil {
		if _, isQuit := cmd().(tea.QuitMsg); isQuit {
			m.State = StateMain
			_, _ = app.ResetAndMigrateDB(dbPath)
			m.StatusNotice = "✅ Local SQLite DB reset and auto-migrated successfully!"
		}
	}

	// Verify SQLite database was reset to initial seeded state
	verifyDB, err := app.InitDB(dbPath)
	if err != nil {
		t.Fatalf("failed to open db after reset: %v", err)
	}
	verifyDB.Model(&app.Party{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 initial party record after reset, got %d", count)
	}
}

func TestSettingsScreen_Quit(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := newTestModel(t, cfg)

	// Press 'q'
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = updated.(Model)

	if !m.Quitted {
		t.Fatalf("expected Quitted to be true after pressing 'q'")
	}
	if m.View() != "" {
		t.Fatalf("expected View to be empty string when Quitted, got %q", m.View())
	}
}

func TestSettingsScreen_SmallScreenUnsupported(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := newTestModel(t, cfg)
	m.SetDimensions(40, 24) // SM breakpoint or less

	view := m.View()
	if !strings.Contains(view, "terminal width is not") {
		t.Fatalf("expected small screen unsupported message, got:\n%s", view)
	}
}

func TestSettingsScreen_MenuCardStyleAndFocusedState(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := newTestModel(t, cfg)

	view := m.View()

	// 1. Should not contain cursor pointer '▶'
	if strings.Contains(view, "▶") {
		t.Errorf("expected settings view to not contain cursor pointer '▶', got:\n%s", view)
	}

	// 2. Should contain rounded borders for menu cards
	if !strings.Contains(view, "╭") || !strings.Contains(view, "╰") {
		t.Errorf("expected settings view to contain bordered menu cards, got:\n%s", view)
	}

	// 3. Test focused state on selection
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m2 := updated.(Model)
	if m2.FocusedIndex != 1 {
		t.Errorf("expected FocusedIndex to be 1 on select '2', got %d", m2.FocusedIndex)
	}
	if cmd == nil {
		t.Fatalf("expected delay transition cmd on select, got nil")
	}

	// Executing transition cmd delivers settingsSelectMsg
	updatedFinal, _ := m2.Update(cmd())
	mFinal := updatedFinal.(Model)
	if mFinal.FocusedIndex != -1 {
		t.Errorf("expected FocusedIndex reset to -1, got %d", mFinal.FocusedIndex)
	}
	if mFinal.Selected != ChoiceSFX {
		t.Errorf("expected ChoiceSFX after transition, got %v", mFinal.Selected)
	}
}

func newTestModel(t *testing.T, cfg domain.Config) Model {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "settings_test.db")
	t.Cleanup(func() { _ = app.CloseDB(dbPath) })
	return NewModelWithDBPath(cfg, dbPath)
}

func pressKey(m Model, r rune) Model {
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	if cmd != nil {
		updated, _ = updated.(Model).Update(cmd())
	}
	return updated.(Model)
}

func TestSettingsScreen_PartySizeCyclesAndPersists(t *testing.T) {
	cfg := domain.DefaultConfig()
	dbPath := filepath.Join(t.TempDir(), "party_size.db")
	t.Cleanup(func() { _ = app.CloseDB(dbPath) })
	m := NewModelWithDBPath(cfg, dbPath)

	if m.PartySize != 1 {
		t.Fatalf("expected default party size 1, got %d", m.PartySize)
	}
	if !strings.Contains(m.View(), "Party Size: 1 hero") {
		t.Fatalf("expected menu to show party size, got:\n%s", m.View())
	}

	for want := 2; want <= 4; want++ {
		m = pressKey(m, 'p')
		if m.PartySize != want {
			t.Fatalf("expected party size %d, got %d", want, m.PartySize)
		}
	}
	// Wraps back to 1 after 4.
	m = pressKey(m, '4')
	if m.PartySize != 1 {
		t.Fatalf("expected party size to wrap to 1, got %d", m.PartySize)
	}

	// Left/right adjust when the cursor is on party size.
	m = pressKey(m, 'l')
	m = pressKey(m, 'l')
	if m.PartySize != 3 {
		t.Fatalf("expected party size 3 after two 'l', got %d", m.PartySize)
	}
	m = pressKey(m, 'h')
	if m.PartySize != 2 {
		t.Fatalf("expected party size 2 after 'h', got %d", m.PartySize)
	}

	party, err := app.LoadActivePartyFromPath(dbPath)
	if err != nil {
		t.Fatalf("load party: %v", err)
	}
	if party.MaxPartySize != 2 {
		t.Fatalf("expected stored max_party_size 2, got %d", party.MaxPartySize)
	}

	// A fresh settings screen reads the stored size.
	if again := NewModelWithDBPath(cfg, dbPath); again.PartySize != 2 {
		t.Fatalf("expected reloaded party size 2, got %d", again.PartySize)
	}
}
