package dungeon

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/sacred_texts"
)

func restParty() []app.Hero {
	hero := func(name string, hp int) app.Hero {
		return app.Hero{Creature: app.Creature{Noun: app.Noun{Name: name}, HP: hp, MaxHP: 10}, Class: "fighter", Level: 1, IsDead: hp == 0}
	}
	return []app.Hero{hero("Ann", 4), hero("Bo", 10), hero("Cy", 0)}
}

func TestEveryRestEncounter(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for _, def := range sacred_texts.RestEncounterCatalog() {
		heroes := restParty()
		logs := playRestEncounter(def, heroes, []int{1, 0}, rng) // happens to Bo, with Ann
		if len(logs) == 0 || strings.ContainsAny(logs[0], "{}") || !strings.Contains(logs[0], "Bo") {
			t.Errorf("%s: bad log %q", def.Key, logs)
		}
		annIsTarget := def.Target != sacred_texts.RestTargetHero
		if healed := heroes[0].HP > 4; healed != (annIsTarget && def.HealDie > 0) {
			t.Errorf("%s: Ann has %d HP", def.Key, heroes[0].HP)
		}
		if def.Status != "" && HasStatus(heroes[0].Creature, def.Status) != annIsTarget {
			t.Errorf("%s: wrong status on Ann: %v", def.Key, heroes[0].Statuses)
		}
		boIsTarget := def.Target != sacred_texts.RestTargetOther
		if def.Status != "" && HasStatus(heroes[1].Creature, def.Status) != boIsTarget {
			t.Errorf("%s: wrong status on Bo: %v", def.Key, heroes[1].Statuses)
		}
	}
}

func TestRestEncountersAreSafe(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	heroes := restParty()
	for range 500 {
		before := heroes[0].HP
		RestEncounter(heroes, rng)
		if heroes[0].HP < before || heroes[0].HP > 10 || heroes[1].HP != 10 {
			t.Fatalf("health went to %d and %d", heroes[0].HP, heroes[1].HP)
		}
	}
	if heroes[0].HP != 10 {
		t.Error("expected a long rest to heal the party")
	}
	if cy := heroes[2]; cy.HP != 0 || !cy.IsDead || len(cy.Statuses) != 0 {
		t.Errorf("a dead hero took part: %+v", cy)
	}
	if logs := RestEncounter(heroes[2:], rng); logs != nil {
		t.Errorf("nobody is alive, got %q", logs)
	}
}

func TestResetAbilities(t *testing.T) {
	heroes := restParty()
	heroes[0].Ability = app.AbilityUse{Cooldown: 3, CombatUses: 1, QuestUses: 1}
	ResetAbilities(heroes)
	if heroes[0].Ability != (app.AbilityUse{}) {
		t.Errorf("got %+v", heroes[0].Ability)
	}
}
