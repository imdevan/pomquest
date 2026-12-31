package dungeon

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/sacred_texts"
)

// RestEncounter plays a random rest encounter on the living heroes and returns
// what happened. Status effects it gives stay on the heroes until combat, where
// they count down as usual.
func RestEncounter(heroes []app.Hero, rng *rand.Rand) []string {
	var living []int
	for i, h := range heroes {
		if isAlive(h) {
			living = append(living, i)
		}
	}
	if len(living) == 0 {
		return nil
	}
	rng.Shuffle(len(living), func(i, j int) { living[i], living[j] = living[j], living[i] })
	return playRestEncounter(sacred_texts.PickRestEncounter(len(living), rng), heroes, living, rng)
}

// playRestEncounter carries out def. The encounter happens to the first hero in
// living, and the second one if it is between two.
func playRestEncounter(def sacred_texts.RestEncounterDef, heroes []app.Hero, living []int, rng *rand.Rand) []string {
	text := strings.ReplaceAll(def.Text, "{hero}", heroDisplayName(heroes[living[0]]))
	if def.NeedsOther() {
		text = strings.ReplaceAll(text, "{other}", heroDisplayName(heroes[living[1]]))
	}
	logs := []string{text}

	var targets []int
	switch def.Target {
	case sacred_texts.RestTargetHero:
		targets = living[:1]
	case sacred_texts.RestTargetOther:
		targets = living[1:2]
	case sacred_texts.RestTargetBoth:
		targets = living[:2]
	case sacred_texts.RestTargetParty:
		targets = living
	}

	for _, i := range targets {
		h := &heroes[i]
		if def.HealDie > 0 {
			if log := healHero(h, rng.Intn(def.HealDie)+1); log != "" {
				logs = append(logs, log)
			}
		}
		if def.Status != "" && ApplyStatus(&h.Creature, def.Status, def.Turns) {
			status, _ := sacred_texts.GetStatusEffect(def.Status)
			logs = append(logs, fmt.Sprintf("%s %s is %s for %d turns", status.Icon(), heroDisplayName(*h), status.Name, def.Turns))
		}
	}
	return logs
}

// ResetAbilities makes every hero's ability ready again, limited ones included.
func ResetAbilities(heroes []app.Hero) {
	for i := range heroes {
		heroes[i].Ability = app.AbilityUse{}
	}
}

// healHero restores up to amount health and returns the log line, or "" if the
// hero was already at full health.
func healHero(h *app.Hero, amount int) string {
	healed := min(amount, h.MaxHP-h.HP)
	if healed <= 0 {
		return ""
	}
	h.HP += healed
	return fmt.Sprintf("💚 %s recovers %d HP", heroDisplayName(*h), healed)
}
