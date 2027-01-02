package questing

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pomquest/internal/adapters/mouse"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/dungeon"
	"github.com/pomquest/internal/sacred_texts"
)

// rest returns a finished quest with the given option (as a key) just chosen.
func rest(t *testing.T, option rune, alarm bool) Model {
	t.Helper()
	m := finishQuest(t, alarm)
	m.StopAlarm()
	rung = nil
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter}) // past the floor summary
	return update(update(m, runeKey(option)), tea.KeyMsg{Type: tea.KeyEnter})
}

// tickRestToEnd ticks until the rest is over.
func tickRestToEnd(t *testing.T, m Model) Model {
	t.Helper()
	for range m.ProgressData.TotalSecs {
		if !m.Resting() {
			t.Fatalf("rest ended early at %ds", m.ProgressData.CurrentSecs)
		}
		m.isTyping = false
		m = update(m, tickMsg{})
	}
	return m
}

func TestRestStartsWithChosenLength(t *testing.T) {
	for option, secs := range map[rune]int{'2': 300, '3': 600} {
		m := rest(t, option, false)
		if p := m.ProgressData; !m.Resting() || p.CurrentSecs != 0 || p.TotalSecs != secs {
			t.Errorf("option %c: state %q, clock %d/%d, want Resting 0/%d", option, m.DungeonState, p.CurrentSecs, p.TotalSecs, secs)
		}
		view := m.View()
		if !strings.Contains(view, "makes camp") || !strings.Contains(view, "Camp") || strings.Contains(view, "Choose One") {
			t.Errorf("option %c: expected the rest scene in the log", option)
		}
	}
}

func TestRestHealsAndReadiesAbilities(t *testing.T) {
	m := rest(t, '3', true)
	for i := range m.partyHeroes {
		m.partyHeroes[i].Ability = app.AbilityUse{Cooldown: 4, QuestUses: 1}
	}
	m.partyHeroes[0].HP = 1
	m = tickRestToEnd(t, m)

	if !m.ChapterEnded() || !strings.Contains(m.View(), "Rested for 10 min") {
		t.Fatalf("expected the summary after a rest, state %q", m.DungeonState)
	}
	if hp := m.partyHeroes[0].HP; hp <= 1 || m.Heroes[0].HP != hp {
		t.Errorf("hero has %d HP and their card shows %d, want more than 1 on both", hp, m.Heroes[0].HP)
	}
	for _, h := range m.partyHeroes {
		if h.Ability != (app.AbilityUse{}) {
			t.Errorf("%s's ability was not reset: %+v", h.Name, h.Ability)
		}
	}
	if len(rung) != 1 || rung[0] != "/rest.mp3" {
		t.Errorf("rang %v, want the rest alarm once", rung)
	}
}

func TestEndOfRestOptions(t *testing.T) {
	m := update(tickRestToEnd(t, rest(t, '3', false)), tea.KeyMsg{Type: tea.KeyEnter}) // past the summary
	m.SetDimensions(140, 60)
	view := m.View()
	for _, want := range []string{"End of rest", "next floor", "25 min", "resting", "5 min"} {
		if !strings.Contains(view, want) {
			t.Errorf("view is missing %q", want)
		}
	}
	if strings.Contains(view, "deep rest") || strings.Contains(view, "exploring") {
		t.Error("expected only the end of rest options")
	}
	if m = update(m, runeKey('3')); m.chapterIdx != 0 {
		t.Errorf("3 selected option %d, want it ignored", m.chapterIdx)
	}

	// Rest again, as often as the player likes.
	for range 2 {
		m = update(update(m, runeKey('2')), tea.KeyMsg{Type: tea.KeyEnter})
		if p := m.ProgressData; !m.Resting() || p.CurrentSecs != 0 || p.TotalSecs != domain.DefaultRestSecs {
			t.Fatalf("state %q, clock %d/%d, want Resting 0/300", m.DungeonState, p.CurrentSecs, p.TotalSecs)
		}
		m = update(tickRestToEnd(t, m), tea.KeyMsg{Type: tea.KeyEnter})
		if !m.ChapterEnded() || m.chapterIdx != 0 || len(m.options()) != 2 {
			t.Fatalf("expected the end of rest options again, state %q", m.DungeonState)
		}
	}

	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if p := m.ProgressData; m.ChapterEnded() || m.Resting() || p.CurrentSecs != 0 || p.TotalSecs != domain.DefaultWorkSecs {
		t.Fatalf("state %q, clock %d/%d, want a new work timer", m.DungeonState, p.CurrentSecs, p.TotalSecs)
	}
	m.endChapter()
	if len(m.options()) != 3 {
		t.Error("expected the end of chapter options after the next floor")
	}
}

func TestEndOfRestLengthsFromTimers(t *testing.T) {
	opts := restOptions(domain.Timers{WorkSecs: 5, RestSecs: 3})
	if opts[0].Secs != 5 || opts[1].Secs != 3 {
		t.Errorf("got %ds and %ds, want 5s and 3s", opts[0].Secs, opts[1].Secs)
	}
}

func TestEndOfRestKeepsLayout(t *testing.T) {
	m := tickRestToEnd(t, rest(t, '2', false))
	for _, size := range [][2]int{{58, 24}, {80, 24}, {80, 34}, {80, 38}, {100, 40}, {140, 60}} {
		m.SetDimensions(size[0], size[1])
		m.DungeonState = "Fighting"
		log := mouse.Scan(m.View())
		m.DungeonState = "Completed"
		for _, summary := range []bool{true, false} {
			m.showSummary = summary
			view := mouse.Scan(m.View())
			if lipgloss.Height(view) != lipgloss.Height(log) || lipgloss.Width(view) != lipgloss.Width(log) {
				t.Errorf("%v: end of rest is %dx%d, log is %dx%d", size, lipgloss.Width(view), lipgloss.Height(view), lipgloss.Width(log), lipgloss.Height(log))
			}
		}
	}
}

func TestShortRestHasEncounters(t *testing.T) {
	m := rest(t, '2', false)
	m.ProgressData.TotalSecs = 3
	before := len(m.LogMessages)
	m = update(m, tickMsg{})
	if len(m.LogMessages) < before+2 { // pacing dots and an encounter
		t.Errorf("no encounter in a 3s rest: %q", m.LogMessages[before:])
	}
}

func TestSpaceDoesNotHurryRest(t *testing.T) {
	m := rest(t, '2', false)
	before := len(m.LogMessages)
	m = update(m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	if !m.Resting() || m.ProgressData.CurrentSecs != 0 || len(m.LogMessages) != before {
		t.Error("expected space to do nothing during a rest")
	}
}

func TestStatusFromRestCarriesIntoFight(t *testing.T) {
	m := finishQuest(t, false)
	m.DungeonState = "Fighting"
	m.ActiveMonsters = []app.Monster{{Creature: app.Creature{Noun: app.Noun{Name: "bat"}, HP: 3, MaxHP: 3}}}
	m.endChapter()
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	m = update(update(m, runeKey('2')), tea.KeyMsg{Type: tea.KeyEnter})
	dungeon.ApplyStatus(&m.partyHeroes[0].Creature, sacred_texts.StatusHarmony, 3)
	m = update(tickRestToEnd(t, m), tea.KeyMsg{Type: tea.KeyEnter}) // past the summary

	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.DungeonState != "Fighting" || len(m.ActiveMonsters) != 1 {
		t.Fatalf("expected the fight to resume, got %q", m.DungeonState)
	}
	if !dungeon.HasStatus(m.partyHeroes[0].Creature, sacred_texts.StatusHarmony) {
		t.Error("expected the effect to still be there")
	}
	if m.restOver || m.ProgressData.TotalSecs != domain.DefaultWorkSecs {
		t.Error("expected a new work timer")
	}
}

func TestSavedRestResumes(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "rest.db")
	t.Cleanup(func() { _ = app.CloseDB(dbPath) })
	hero := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: "Bram"}, HP: 8, MaxHP: 8}, Class: "fighter", Level: 1}
	if err := app.SaveRecruitedHeroToPath(dbPath, 0, hero); err != nil {
		t.Fatal(err)
	}
	cfg := domain.DefaultConfig()
	cfg.CharDelay = 0
	m := NewModelWithDBPath(cfg, dbPath)
	m.endChapter()
	m.startRest(300)
	m.ProgressData.CurrentSecs = 100
	m.rest.AddHealed("Bram", 2)
	m.saveCurrentState()

	party, _ := app.LoadActivePartyFromPath(dbPath)
	state, _ := app.LoadActiveGameStateFromPath(dbPath)
	if !app.IsPartyQuesting(party, state) {
		t.Fatal("expected a saved rest to be offered as a quest to continue")
	}
	cfg.Timers.WorkSecs = 5 // --time sets the work length, not the rest in progress
	m = NewModelWithDBPath(cfg, dbPath)
	if p := m.ProgressData; !m.Resting() || p.CurrentSecs != 100 || p.TotalSecs != 300 {
		t.Fatalf("state %q, clock %d/%d, want Resting 100/300", m.DungeonState, p.CurrentSecs, p.TotalSecs)
	}
	if m.rest.Healed["Bram"] != 2 {
		t.Errorf("resumed with tally %+v", m.rest)
	}
	if m.resumeState != "Entering" {
		t.Errorf("resumes %q, want Entering", m.resumeState)
	}
}

func TestRestartFromRestUsesWorkTimer(t *testing.T) {
	resting := rest(t, '2', false)
	for name, m := range map[string]Model{"resting": resting, "rested": tickRestToEnd(t, resting)} {
		m.restart()
		if p := m.ProgressData; m.DungeonState != "Entering" || p.CurrentSecs != 0 || p.TotalSecs != domain.DefaultWorkSecs {
			t.Errorf("%s: state %q, clock %d/%d", name, m.DungeonState, p.CurrentSecs, p.TotalSecs)
		}
	}
}
