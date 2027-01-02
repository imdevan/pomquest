package questing

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/sacred_texts"
	"github.com/pomquest/internal/ui"
)

func TestRestSummaryContent(t *testing.T) {
	hero := func(name string, hp int, effects ...app.StatusEffect) app.Hero {
		return app.Hero{Creature: app.Creature{Noun: app.Noun{Name: name}, HP: hp, MaxHP: 10, Statuses: effects}, IsDead: hp == 0}
	}
	heroes := []app.Hero{
		hero("Ann", 8),
		hero("Bo", 10, app.StatusEffect{Key: sacred_texts.StatusInspired, Turns: 2}),
		hero("Cy", 0, app.StatusEffect{Key: sacred_texts.StatusOnFire, Turns: 2}),
	}
	var tally app.RestTally
	tally.AddHealed("Ann", 1)
	tally.AddHealed("Ann", 2)
	view := NewRestSummary(ui.Theme{}, tally, heroes, 300, 96, 18).View()
	for _, want := range []string{"Rested for 5 min", "Ann +3 HP (8/10)", "abilities ready", "Bo is inspired", "Continue"} {
		if !strings.Contains(view, want) {
			t.Errorf("summary is missing %q", want)
		}
	}
	if strings.Contains(view, "Bo +") || strings.Contains(view, "Cy") {
		t.Errorf("expected no healing for Bo and nothing for a dead hero:\n%s", view)
	}
}

func TestRestTally(t *testing.T) {
	m := rest(t, '3', false)
	m.partyHeroes[0].HP = 1
	m = tickRestToEnd(t, m)
	name, gained := m.partyHeroes[0].Name, m.partyHeroes[0].HP-1
	if gained <= 0 || m.rest.Healed[name] != gained {
		t.Fatalf("tallied %d HP for %s, want %d", m.rest.Healed[name], name, gained)
	}
	if view := m.View(); !strings.Contains(view, fmt.Sprintf("%s +%d HP", name, gained)) || strings.Contains(view, "next floor") {
		t.Error("expected the summary before the options")
	}
	if got := savedQuest(t, m).Rest.Healed[name]; got != gained {
		t.Errorf("saved %d HP, want %d", got, gained)
	}

	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if view := m.View(); m.showSummary || !strings.Contains(view, "End of rest") {
		t.Error("expected the options after the summary")
	}
	m = update(update(m, runeKey('2')), tea.KeyMsg{Type: tea.KeyEnter})
	if !m.Resting() || len(m.rest.Healed) != 0 {
		t.Errorf("expected another rest with a new tally, got %+v", m.rest)
	}
}
