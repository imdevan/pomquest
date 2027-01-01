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
)

func runeKey(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }

func savedQuest(t *testing.T, m Model) app.Quest {
	t.Helper()
	state, err := app.LoadActiveGameStateFromPath(m.DBPath)
	if err != nil || state.CurrentQuest == nil {
		t.Fatalf("no saved quest: %v", err)
	}
	return *state.CurrentQuest
}

func TestTimerEndShowsChapterScreen(t *testing.T) {
	m := finishQuest(t, false)
	if !m.ChapterEnded() {
		t.Fatalf("expected the chapter to end, state %q", m.DungeonState)
	}
	if view := m.View(); !strings.Contains(view, "Floor cleared") || strings.Contains(view, "Choose One") {
		t.Error("expected the floor summary before the options")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	view := m.View()
	for _, want := range []string{"Choose One", "continue", "exploring", "10 min", "deep rest", "5 min", m.Heroes[0].Name} {
		if !strings.Contains(view, want) {
			t.Errorf("view is missing %q", want)
		}
	}
	if strings.Contains(view, "FOCUS TIMER EXPIRED") {
		t.Error("expected the log to be hidden")
	}
	if q := savedQuest(t, m); q.Status != "Completed" {
		t.Errorf("saved status %q, want Completed", q.Status)
	}
}

func TestChapterScreenKeepsLayout(t *testing.T) {
	m := finishQuest(t, false)
	for _, size := range [][2]int{{58, 24}, {80, 24}, {80, 34}, {80, 38}, {58, 48}, {100, 40}, {140, 60}} {
		m.SetDimensions(size[0], size[1])
		m.DungeonState = "Fighting"
		log := mouse.Scan(m.View())
		m.DungeonState = "Completed"
		chapter := mouse.Scan(m.View())
		m.showSummary = !m.showSummary
		other := mouse.Scan(m.View())
		for _, view := range []string{chapter, other} {
			if lipgloss.Height(view) != lipgloss.Height(log) || lipgloss.Width(view) != lipgloss.Width(log) {
				t.Errorf("%v: chapter is %dx%d, log is %dx%d", size, lipgloss.Width(view), lipgloss.Height(view), lipgloss.Width(log), lipgloss.Height(log))
			}
		}
	}
}

func TestContinueExploringResumesFight(t *testing.T) {
	m := finishQuest(t, false)
	m.DungeonState = "Fighting"
	m.ActiveMonsters = []app.Monster{{Creature: app.Creature{Noun: app.Noun{Name: "bat"}, HP: 3, MaxHP: 3}}}
	m.endChapter()

	m = update(m, tea.KeyMsg{Type: tea.KeyEnter}) // past the summary
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.ChapterEnded() || m.DungeonState != "Fighting" || len(m.ActiveMonsters) != 1 {
		t.Fatalf("expected the fight to resume, got %q with %d monsters", m.DungeonState, len(m.ActiveMonsters))
	}
	if p := m.ProgressData; p.CurrentSecs != 0 || p.TotalSecs != 600 {
		t.Errorf("clock %d/%d, want 0/600", p.CurrentSecs, p.TotalSecs)
	}
	if q := savedQuest(t, m); q.Status != "Active" || q.TotalSecs != 600 {
		t.Errorf("saved %q with %ds, want Active with 600s", q.Status, q.TotalSecs)
	}
	m.isTyping = false
	if m = update(m, tickMsg{}); m.ProgressData.CurrentSecs != 1 {
		t.Error("expected the clock to run again")
	}
}

func TestChapterSelection(t *testing.T) {
	m := update(finishQuest(t, false), tea.KeyMsg{Type: tea.KeyEnter})
	if m = update(m, tea.KeyMsg{Type: tea.KeyLeft}); m.chapterIdx != 2 {
		t.Fatalf("expected left to wrap to the last option, got %d", m.chapterIdx)
	}
	if m = update(m, runeKey('l')); m.chapterIdx != 0 {
		t.Fatalf("expected right to wrap to the first option, got %d", m.chapterIdx)
	}
	if m = update(m, runeKey('2')); m.chapterIdx != 1 || !m.ChapterEnded() {
		t.Fatalf("expected 2 to select rest without starting it, got %d", m.chapterIdx)
	}
	if m = update(m, runeKey('p')); !m.PauseMenu.Visible {
		t.Error("expected p to open the pause menu")
	}
}

func TestChapterRestLengthsFromTimers(t *testing.T) {
	opts := chapterOptions(domain.Timers{RestSecs: 3, LongRestSecs: 90})
	if a, b := formatLength(opts[1].Secs), formatLength(opts[2].Secs); a != "3s" || b != "1m30s" {
		t.Errorf("got %q and %q", a, b)
	}
}

func TestDefeatedPartyGetsNoChapterScreen(t *testing.T) {
	m := finishQuest(t, false)
	m.DungeonState = "Defeat"
	m.advanceDungeonCycle()
	if m.ChapterEnded() {
		t.Error("expected a defeated party to stay defeated")
	}
	m.DungeonState = "Fighting"
	for i := range m.partyHeroes {
		m.partyHeroes[i].HP, m.partyHeroes[i].IsDead = 0, true
	}
	m.endChapter()
	if m.DungeonState != "Defeat" {
		t.Errorf("state %q, want Defeat", m.DungeonState)
	}
}

func TestFinishedQuestOpensOnChapterScreen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "chapter.db")
	t.Cleanup(func() { _ = app.CloseDB(dbPath) })
	quest := app.Quest{Title: "Cave", TotalSecs: 1500, ElapsedSecs: 1500, DungeonState: "InRoom", Status: "Active"}
	if _, err := app.SaveActiveQuestToPath(dbPath, quest); err != nil {
		t.Fatal(err)
	}
	m := NewModelWithDBPath(domain.DefaultConfig(), dbPath)
	if !m.ChapterEnded() || m.resumeState != "InRoom" {
		t.Errorf("state %q resuming %q, want Completed resuming InRoom", m.DungeonState, m.resumeState)
	}
}

func TestChapterCardsArePortrait(t *testing.T) {
	for _, size := range [][2]int{{96, 18}, {96, 15}, {80, 11}, {58, 18}, {58, 8}} {
		c := ChapterComponent{width: size[0], height: size[1], options: chapterOptions(domain.Timers{})}
		w, h, _ := c.cardSize((size[0]-2)/3 - 2)
		// Cells are about twice as tall as wide.
		if h < minPortraitHeight || w >= 2*h {
			t.Errorf("%v: card is %dx%d, want portrait", size, w, h)
		}
		if got := lipgloss.Height(mouse.Scan(c.View())); got != size[1] {
			t.Errorf("%v: rendered %d rows", size, got)
		}
	}
}
