package questing

import (
	"fmt"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/sacred_texts"
	"github.com/pomquest/internal/ui"
)

// recordHealed adds the health the party gained since before, the health of
// each hero, to the rest's tally.
func (m *Model) recordHealed(before []int) {
	for i, h := range m.partyHeroes {
		if gained := h.HP - before[i]; gained > 0 {
			m.rest.AddHealed(h.Name, gained)
		}
	}
}

// heroHealth returns the health of each hero.
func (m Model) heroHealth() []int {
	hp := make([]int, len(m.partyHeroes))
	for i, h := range m.partyHeroes {
		hp[i] = h.HP
	}
	return hp
}

// NewRestSummary summarizes a rest of secs: the health recovered, and the state
// the party goes on in, with the status effects they take into combat.
func NewRestSummary(theme ui.Theme, rest app.RestTally, heroes []app.Hero, secs, width, height int) SummaryComponent {
	var healed []string
	status := []string{"✨ abilities ready"}
	for _, h := range heroes {
		if hp := rest.Healed[h.Name]; hp > 0 {
			healed = append(healed, fmt.Sprintf("%s +%d HP (%d/%d)", h.Name, hp, h.HP, h.MaxHP))
		}
		if h.IsDead || h.HP <= 0 {
			continue
		}
		for _, e := range h.Statuses {
			if def, ok := sacred_texts.GetStatusEffect(e.Key); ok {
				status = append(status, fmt.Sprintf("%s %s is %s", sacred_texts.StatusBadges([]app.StatusEffect{e}), h.Name, def.Name))
			}
		}
	}
	return SummaryComponent{
		theme:   theme,
		heading: fmt.Sprintf("🏕️ Rested for %s", formatLength(secs)),
		left:    summaryList{"Health recovered", healed},
		right:   summaryList{"Party status", status},
		width:   width,
		height:  height,
	}
}
