package dungeon

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/pomquest/internal/app"
	st "github.com/pomquest/internal/sacred_texts"
)

func testHero(name string, hp int) app.Hero {
	return app.Hero{Creature: app.Creature{Noun: app.Noun{Name: name}, HP: hp, MaxHP: 20, Attack: 3}}
}

func testMonster(name string, hp int) app.Monster {
	return app.Monster{Creature: app.Creature{Noun: app.Noun{Name: name}, HP: hp, MaxHP: 20, Attack: 3}}
}

// step runs one phase of the first combatant's turn.
func step(phase int, state *TurnCycleState, attacker Combatant, heroes []app.Hero, monsters *[]app.Monster) TurnResult {
	queue := []Combatant{attacker, attacker}
	idx := 0
	return ExecuteCombatTurnCycle(&queue, &idx, &phase, state, heroes, monsters, rand.New(rand.NewSource(1)))
}

var (
	heroTurn = Combatant{IsHero: true}
	monTurn  = Combatant{}
)

func TestApplyStatus(t *testing.T) {
	c := app.Creature{HP: 5}
	if !ApplyStatus(&c, st.StatusOnFire, 3) || !ApplyStatus(&c, st.StatusOnFire, 2) {
		t.Fatal("expected on_fire to apply")
	}
	if len(c.Statuses) != 1 || c.Statuses[0].Turns != 3 {
		t.Errorf("expected one effect keeping 3 turns, got %+v", c.Statuses)
	}
	if ApplyStatus(&c, "nope", 1) || ApplyStatus(&c, st.StatusGuarded, 1) || ApplyStatus(&c, st.StatusMarked, 0) {
		t.Error("expected unknown, combat-long and zero-turn effects to be refused")
	}
	if ApplyStatus(&app.Creature{}, st.StatusMarked, 1) {
		t.Error("expected a dead creature to be refused")
	}
}

func TestStatusDamageModifiers(t *testing.T) {
	for _, tc := range []struct {
		name             string
		attacker, target []string
		want             int
	}{
		{"none", nil, nil, 4},
		{"marked", nil, []string{st.StatusMarked}, 6},
		{"vulnerable", nil, []string{st.StatusVulnerable}, 6},
		{"marked and vulnerable", nil, []string{st.StatusMarked, st.StatusVulnerable}, 9},
		{"enraged target", nil, []string{st.StatusEnraged}, 5},
		{"inspired attacker", []string{st.StatusInspired}, nil, 6},
		{"enraged attacker", []string{st.StatusEnraged}, nil, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			heroes := []app.Hero{testHero("Hero", 20)}
			monsters := []app.Monster{testMonster("Goblin", 20)}
			for _, k := range tc.attacker {
				ApplyStatus(&heroes[0].Creature, k, 2)
			}
			for _, k := range tc.target {
				ApplyStatus(&monsters[0].Creature, k, 2)
			}
			step(4, &TurnCycleState{Dmg: 4}, heroTurn, heroes, &monsters)
			if got := 20 - monsters[0].HP; got != tc.want {
				t.Errorf("expected %d damage, got %d", tc.want, got)
			}
		})
	}
}

func TestStatusRollModifiers(t *testing.T) {
	// The same seed gives the same dice, so totals can be compared directly.
	attack := func(key string) TurnCycleState {
		heroes := []app.Hero{testHero("Hero", 20)}
		ApplyStatus(&heroes[0].Creature, key, 1)
		monsters := []app.Monster{testMonster("Goblin", 20)}
		state := TurnCycleState{}
		step(1, &state, heroTurn, heroes, &monsters)
		return state
	}
	defend := func(key string) TurnCycleState {
		heroes := []app.Hero{testHero("Hero", 20)}
		heroes[0].Con = 3
		ApplyStatus(&heroes[0].Creature, key, 1)
		monsters := []app.Monster{testMonster("Goblin", 20)}
		state := TurnCycleState{AtkTotal: 10}
		step(3, &state, monTurn, heroes, &monsters)
		return state
	}

	if s := attack(st.StatusMockery); s.AtkTotal != scale(s.AtkD1+s.AtkD2+3, 0.75) {
		t.Errorf("mockery: unexpected attack total %d", s.AtkTotal)
	}
	if s := defend(st.StatusInspired); s.DefTotal != scale(s.DefD+3, 1.5) {
		t.Errorf("inspired: unexpected defense total %d", s.DefTotal)
	}
	if s := defend(st.StatusEnraged); s.DefTotal != s.DefD+3-4 {
		t.Errorf("enraged: unexpected defense total %d", s.DefTotal)
	}
	if s := defend(st.StatusHarmony); s.DefStatVal != 5 {
		t.Errorf("harmony: expected Con 5, got %d", s.DefStatVal)
	}
}

func TestHarmonyActsEarlier(t *testing.T) {
	heroes := []app.Hero{testHero("Fast", 10), testHero("Monk", 10)}
	heroes[0].Dex = 1
	ApplyStatus(&heroes[1].Creature, st.StatusHarmony, 1)
	if q := BuildTurn(heroes, nil, nil); q[0].Name != "Monk" {
		t.Errorf("expected harmony's Dex to move the monk first, got %q", q[0].Name)
	}
}

func TestOnFireTicksAfterOwnTurnOnly(t *testing.T) {
	heroes := []app.Hero{testHero("Hero", 20)}
	monsters := []app.Monster{testMonster("Goblin", 20)}
	ApplyStatus(&heroes[0].Creature, st.StatusOnFire, 2)

	step(4, &TurnCycleState{IsMiss: true}, monTurn, heroes, &monsters)
	if heroes[0].HP != 20 || heroes[0].Statuses[0].Turns != 2 {
		t.Fatalf("expected no tick on another creature's turn, got %+v", heroes[0].Creature)
	}

	res := step(4, &TurnCycleState{IsMiss: true}, heroTurn, heroes, &monsters)
	if lost := 20 - heroes[0].HP; lost < 1 || lost > 2 {
		t.Errorf("expected 1-2 fire damage, got %d", lost)
	}
	if !strings.Contains(strings.Join(res.ActionLogs, "\n"), "burns for") {
		t.Errorf("expected a burn log, got %v", res.ActionLogs)
	}

	res = step(4, &TurnCycleState{IsMiss: true}, heroTurn, heroes, &monsters)
	if HasStatus(heroes[0].Creature, st.StatusOnFire) {
		t.Error("expected on_fire to run out after two turns")
	}
	if !strings.Contains(strings.Join(res.ActionLogs, "\n"), "no longer on fire") {
		t.Errorf("expected an expiry log, got %v", res.ActionLogs)
	}
}

func TestDeathOnOwnTurn(t *testing.T) {
	t.Run("last monster burns", func(t *testing.T) {
		heroes := []app.Hero{testHero("Hero", 20)}
		monsters := []app.Monster{testMonster("Goblin", 1)}
		ApplyStatus(&monsters[0].Creature, st.StatusOnFire, 3)
		res := step(4, &TurnCycleState{IsMiss: true}, monTurn, heroes, &monsters)
		if len(monsters) != 0 || res.DungeonState != "Victory" || !res.QueueReset {
			t.Errorf("expected victory, got %+v with %d monsters", res, len(monsters))
		}
	})
	t.Run("last hero dies to recoil", func(t *testing.T) {
		heroes := []app.Hero{testHero("Hero", 1)}
		monsters := []app.Monster{testMonster("Goblin", 5)}
		res := step(4, &TurnCycleState{IsCritMiss: true, IsMiss: true}, heroTurn, heroes, &monsters)
		if !heroes[0].IsDead || res.DungeonState != "Defeat" {
			t.Errorf("expected defeat, got %+v", res)
		}
		if !strings.Contains(strings.Join(res.ActionLogs, "\n"), "Hero dies") {
			t.Errorf("expected a death log, got %v", res.ActionLogs)
		}
	})
}

func TestGuardRedirectsAttacks(t *testing.T) {
	heroes := []app.Hero{testHero("Ward", 10), testHero("Guard", 10)}
	heroes[0].Con = 9
	monsters := []app.Monster{testMonster("Goblin", 20)}
	if !StartGuard(heroes, 1, 0) {
		t.Fatal("expected the guard to start")
	}

	state := TurnCycleState{}
	res := step(0, &state, monTurn, heroes, &monsters)
	if state.TargetHeroIdx != 1 {
		t.Errorf("expected the guard to be targeted, got hero %d", state.TargetHeroIdx)
	}
	if len(res.ActionLogs) == 0 {
		t.Error("expected a declaration log")
	}

	// 10 HP - 6 = 4, too hurt to keep guarding.
	step(4, &TurnCycleState{Dmg: 6, TargetHeroIdx: 1}, monTurn, heroes, &monsters)
	if HasStatus(heroes[1].Creature, st.StatusGuarding) || HasStatus(heroes[0].Creature, st.StatusGuarded) {
		t.Error("expected the guard to end below 5 HP")
	}
}

func TestGuardEnds(t *testing.T) {
	guarding := func(h app.Hero) bool { return HasStatus(h.Creature, st.StatusGuarding) }
	guarded := func(h app.Hero) bool { return HasStatus(h.Creature, st.StatusGuarded) }

	t.Run("guard dies", func(t *testing.T) {
		heroes := []app.Hero{testHero("Ward", 10), testHero("Guard", 5)}
		monsters := []app.Monster{testMonster("Goblin", 20)}
		StartGuard(heroes, 1, 0)
		step(5, &TurnCycleState{TargetHeroIdx: 1}, monTurn, heroes, &monsters)
		if !guarded(heroes[0]) {
			t.Fatal("expected the guard to hold while alive")
		}
		heroes[1].HP = 0
		step(5, &TurnCycleState{TargetHeroIdx: 1}, monTurn, heroes, &monsters)
		if guarded(heroes[0]) || guarding(heroes[1]) {
			t.Error("expected the guard to end on death")
		}
	})
	t.Run("combat ends", func(t *testing.T) {
		heroes := []app.Hero{testHero("Ward", 10), testHero("Guard", 10)}
		StartGuard(heroes, 1, 0)
		ApplyStatus(&heroes[0].Creature, st.StatusHarmony, 2)
		EndCombat(heroes)
		if guarded(heroes[0]) || guarding(heroes[1]) || !HasStatus(heroes[0].Creature, st.StatusHarmony) {
			t.Error("expected only the guard to end with combat")
		}
	})
	t.Run("replaced", func(t *testing.T) {
		heroes := []app.Hero{testHero("A", 10), testHero("Guard", 10), testHero("C", 10)}
		StartGuard(heroes, 1, 0)
		StartGuard(heroes, 1, 2)
		if guarded(heroes[0]) || !guarded(heroes[2]) || len(heroes[1].Statuses) != 1 {
			t.Error("expected the new guard to replace the old one")
		}
	})
	t.Run("refused", func(t *testing.T) {
		heroes := []app.Hero{testHero("A", 10), testHero("Weak", 4)}
		if StartGuard(heroes, 1, 0) || StartGuard(heroes, 0, 0) || StartGuard(heroes, 0, 9) {
			t.Error("expected invalid guards to be refused")
		}
	})
}
