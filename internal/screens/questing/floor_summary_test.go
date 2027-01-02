package questing

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"

	"github.com/pomquest/internal/adapters/mouse"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/ui"
)

func monster(name string, hp int) app.Monster {
	return app.Monster{Creature: app.Creature{Noun: app.Noun{Name: name}, HP: hp, MaxHP: 1}}
}

func TestFloorSummaryListsSpoils(t *testing.T) {
	m := finishQuest(t, false)
	m.floor = app.FloorSpoils{Coins: 42, Loot: 3}
	m.floor.AddFelled(monster("bat", 0))
	m.floor.AddFelled(monster("bat", 0))
	m.floor.AddFelled(monster("rat", 0))
	view := m.View()
	for _, want := range []string{"Floor cleared", "42c", "loot x3", "bat x2", "rat x1", "Continue"} {
		if !strings.Contains(view, want) {
			t.Errorf("summary is missing %q", want)
		}
	}
}

func TestFloorTallyFromCombat(t *testing.T) {
	m := finishQuest(t, false)
	m = update(update(m, tea.KeyMsg{Type: tea.KeyEnter}), tea.KeyMsg{Type: tea.KeyEnter})
	m.DungeonState = "Fighting"
	m.ActiveMonsters = []app.Monster{monster("bat", 1), monster("bat", 1)}
	coins, loot := m.Supplies.Coins, m.Supplies.Loot
	for i := 0; i < 2000 && m.DungeonState != "Entering"; i++ {
		for h := range m.partyHeroes { // keep the party alive
			m.partyHeroes[h].HP, m.partyHeroes[h].IsDead = 10, false
		}
		m.advanceDungeonCycle()
	}
	if len(m.floor.Felled) != 1 || m.floor.Felled[0].Count != 2 {
		t.Fatalf("felled %+v, want 2 bats", m.floor.Felled)
	}
	if m.floor.Coins != m.Supplies.Coins-coins || m.floor.Loot != m.Supplies.Loot-loot {
		t.Errorf("tallied %d coins and %d loot, party gained %d and %d", m.floor.Coins, m.floor.Loot, m.Supplies.Coins-coins, m.Supplies.Loot-loot)
	}

	// The tally survives a save, and the next floor starts a new one.
	m.saveCurrentState()
	if q := savedQuest(t, m); len(q.Floor.Felled) != 1 || q.Floor.Coins != m.floor.Coins {
		t.Errorf("saved %+v, want %+v", q.Floor, m.floor)
	}
	m.endChapter()
	m = update(update(m, tea.KeyMsg{Type: tea.KeyEnter}), tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.floor.Felled) != 0 || m.floor.Coins != 0 {
		t.Errorf("expected a new tally, got %+v", m.floor)
	}
}

func TestFloorSummaryContinueClick(t *testing.T) {
	m := finishQuest(t, false)
	mouse.Scan(m.View())
	var z *zone.ZoneInfo
	for range 50 { // zones register in the background
		if z = zone.Get(summaryContinueZoneID); !z.IsZero() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if z.IsZero() {
		t.Fatal("the continue button has no zone")
	}
	click := func(x, y int) tea.MouseMsg {
		return tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
	}
	if got := update(m, click(0, 0)); !got.showSummary {
		t.Error("expected a click elsewhere to do nothing")
	}
	if got := update(m, click(z.StartX, z.StartY)); got.showSummary || !got.ChapterEnded() {
		t.Error("expected a click on continue to show the options")
	}
}

func TestFloorSummaryFits(t *testing.T) {
	var floor app.FloorSpoils
	for i := range 20 {
		floor.AddFelled(monster(fmt.Sprintf("a monster with quite a long name %d", i), 0))
	}
	for _, f := range []app.FloorSpoils{{}, floor} {
		for _, size := range [][2]int{{96, 18}, {58, 12}, {58, 8}, {58, 7}, {58, 5}, {40, 4}} {
			view := mouse.Scan(NewFloorSummary(ui.Theme{}, f, size[0], size[1]).View())
			if lipgloss.Height(view) != size[1] || lipgloss.Width(view) != size[0] || !strings.Contains(view, "Continue") {
				t.Errorf("%v: rendered %dx%d:\n%s", size, lipgloss.Width(view), lipgloss.Height(view), view)
			}
			lines := strings.Split(view, "\n")
			if strings.TrimSpace(lines[len(lines)-1]) == "" {
				t.Errorf("%v: expected the button on the bottom row:\n%s", size, view)
			}
		}
	}
}
