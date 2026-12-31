package sacred_texts

import (
	"math/rand"
	"strings"
	"testing"
)

func TestRestEncounterCatalog(t *testing.T) {
	seen := map[string]bool{}
	healing, total := 0, 0
	catalog := RestEncounterCatalog()
	for _, d := range catalog {
		if seen[d.Key] {
			t.Errorf("duplicate encounter %q", d.Key)
		}
		seen[d.Key] = true
		if d.Weight <= 0 {
			t.Errorf("%q can never happen", d.Key)
		}
		if strings.Contains(d.Text, "{other}") != d.NeedsOther() {
			t.Errorf("%q: {other} in the text does not match its target", d.Key)
		}
		if d.Status != "" {
			// Only turn-counted effects carry over into combat.
			if def, ok := GetStatusEffect(d.Status); !ok || def.Duration != DurationTurns || d.Turns < 1 {
				t.Errorf("%q has an unusable status %q for %d turns", d.Key, d.Status, d.Turns)
			}
		}
		if d.Key != "sleep" && d.Weight >= catalog[0].Weight {
			t.Errorf("%q is as common as sleeping", d.Key)
		}
		total += d.Weight
		if d.HealDie > 0 {
			healing += d.Weight
		}
	}
	if healing*2 <= total {
		t.Errorf("small heals are %d of %d, want most", healing, total)
	}
}

func TestPickRestEncounterForLoneHero(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for range 1000 {
		if d := PickRestEncounter(1, rng); d.NeedsOther() {
			t.Fatalf("%q needs two heroes", d.Key)
		}
	}
}
