package dungeon

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/pomquest/internal/app"
	st "github.com/pomquest/internal/sacred_texts"
)

func classHero(class string, hp int) app.Hero {
	h := testHero(class, hp)
	h.Class = class
	h.Level = 1
	return h
}

// takeTurn runs the first hero's whole turn and returns its logs.
func takeTurn(t *testing.T, heroes []app.Hero, monsters *[]app.Monster, seed int64) []string {
	t.Helper()
	queue := []Combatant{heroTurn}
	idx, phase := 0, 0
	state := TurnCycleState{}
	rng := rand.New(rand.NewSource(seed))
	var logs []string
	for range 20 {
		res := ExecuteCombatTurnCycle(&queue, &idx, &phase, &state, heroes, monsters, rng)
		logs = append(logs, res.ActionLogs...)
		if idx >= len(queue) {
			return logs
		}
	}
	t.Fatalf("turn never ended: %v", logs)
	return nil
}

func countLogs(logs []string, text string) int {
	n := 0
	for _, l := range logs {
		if strings.Contains(l, text) {
			n++
		}
	}
	return n
}

func turnsOf(c app.Creature, key string) int {
	if i := statusIndex(c, key); i >= 0 {
		return c.Statuses[i].Turns
	}
	return 0
}

func TestFighterAttacksTwice(t *testing.T) {
	for seed := range int64(30) {
		heroes := []app.Hero{classHero("fighter", 20)}
		monsters := []app.Monster{testMonster("A", 100)}
		if n := countLogs(takeTurn(t, heroes, &monsters, seed), "attacks 👾 A"); n < 2 {
			t.Fatalf("seed %d: expected two attacks, got %d", seed, n)
		}
		if heroes[0].Ability.Cooldown != 9 {
			t.Fatalf("expected a fresh cooldown of 9, got %d", heroes[0].Ability.Cooldown)
		}
		logs := takeTurn(t, heroes, &monsters, seed)
		if countLogs(logs, "uses") != 0 || heroes[0].Ability.Cooldown != 8 {
			t.Fatalf("expected a normal turn on cooldown, got %v", logs)
		}
	}
}

func TestFighterSecondAttackAfterKill(t *testing.T) {
	heroes := []app.Hero{classHero("fighter", 20)}
	monsters := []app.Monster{testMonster("A", 0), testMonster("B", 20)}
	queue := []Combatant{monTurn, heroTurn, {MonsterIdx: 1}}
	idx, phase := 1, 5
	state := TurnCycleState{AbilityUsed: true, ExtraAttack: true}
	rng := rand.New(rand.NewSource(1))

	ExecuteCombatTurnCycle(&queue, &idx, &phase, &state, heroes, &monsters, rng)
	res := ExecuteCombatTurnCycle(&queue, &idx, &phase, &state, heroes, &monsters, rng)
	if len(monsters) != 1 || countLogs(res.ActionLogs, "attacks 👾 B") != 1 {
		t.Errorf("expected the second attack to hit the next monster, got %v", res.ActionLogs)
	}

	// Killing the last monster ends the fight, extra attack or not.
	monsters[0].HP = 0
	phase, state = 5, TurnCycleState{AbilityUsed: true, ExtraAttack: true}
	if res = ExecuteCombatTurnCycle(&queue, &idx, &phase, &state, heroes, &monsters, rng); res.DungeonState != "Victory" {
		t.Errorf("expected victory, got %+v", res)
	}
}

func TestMonsterAbilities(t *testing.T) {
	for _, tc := range []struct {
		class, status string
		min, max      int
		onlyBiggest   bool
	}{
		{"wizard", st.StatusOnFire, 4, 7, false},
		{"bard", st.StatusMockery, 3, 3, false},
		{"ranger", st.StatusMarked, 3, 3, true},
	} {
		t.Run(tc.class, func(t *testing.T) {
			heroes := []app.Hero{classHero(tc.class, 20)}
			monsters := []app.Monster{testMonster("Small", 50), testMonster("Big", 90)}
			logs := takeTurn(t, heroes, &monsters, 1)
			if countLogs(logs, "attacks") != 0 {
				t.Errorf("expected the ability to replace the attack, got %v", logs)
			}
			small, big := turnsOf(monsters[0].Creature, tc.status), turnsOf(monsters[1].Creature, tc.status)
			if big < tc.min || big > tc.max || (small == 0) != tc.onlyBiggest {
				t.Errorf("unexpected turns: small %d, big %d", small, big)
			}
			// Neither fireball nor mark is repeated while it is still active.
			heroes[0].Ability.Cooldown = 0
			logs = takeTurn(t, heroes, &monsters, 1)
			if repeated := countLogs(logs, "uses") > 0; repeated != (tc.class == "bard") {
				t.Errorf("unexpected second turn: %v", logs)
			}
			if tc.onlyBiggest && countLogs(logs, "attacks 👾 Big") != 1 {
				t.Errorf("expected heroes to attack the marked monster, got %v", logs)
			}
		})
	}
}

func TestSelfBuffsLastFullTurns(t *testing.T) {
	for class, status := range map[string]string{"barbarian": st.StatusEnraged, "monk": st.StatusHarmony} {
		heroes := []app.Hero{classHero(class, 20)}
		monsters := []app.Monster{testMonster("A", 500)}
		takeTurn(t, heroes, &monsters, 1)
		if got := turnsOf(heroes[0].Creature, status); got != 3 {
			t.Errorf("%s: expected 3 turns left after the ability turn, got %d", class, got)
		}
	}
}

func TestPaladinInspireLimit(t *testing.T) {
	heroes := []app.Hero{classHero("paladin", 20), testHero("Ally", 20), testHero("Dead", 0)}
	monsters := []app.Monster{testMonster("A", 500)}
	for use := 1; use <= 3; use++ {
		heroes[0].Ability.Cooldown = 0
		used := countLogs(takeTurn(t, heroes, &monsters, 1), "uses") == 1
		if used != (use <= 2) {
			t.Errorf("use %d: used = %v", use, used)
		}
	}
	if turnsOf(heroes[1].Creature, st.StatusInspired) != 3 || len(heroes[2].Statuses) != 0 {
		t.Error("expected only living heroes to be inspired for 3 turns")
	}
	heroes[0].Ability.Cooldown = 0
	EndCombat(heroes)
	if _, ready := readyAbility(heroes, 0, monsters); !ready {
		t.Error("expected the limit to reset after combat")
	}
}

func TestWarlockResurrectsOncePerQuest(t *testing.T) {
	heroes := []app.Hero{classHero("warlock", 20), testHero("Fallen", 0)}
	monsters := []app.Monster{testMonster("A", 500)}
	if _, ready := readyAbility(heroes[:1], 0, monsters); ready {
		t.Error("expected nothing to resurrect")
	}
	heroes[1].IsDead, heroes[1].Status = true, "Dead"
	takeTurn(t, heroes, &monsters, 1)
	if h := heroes[1]; h.IsDead || h.HP != 10 || h.Status != "Healthy" {
		t.Errorf("expected the hero back at half health, got %+v", h)
	}
	heroes[1].HP, heroes[1].IsDead = 0, true
	EndCombat(heroes)
	if _, ready := readyAbility(heroes, 0, monsters); ready {
		t.Error("expected one resurrection per quest")
	}
}

func TestRogueSneakAttack(t *testing.T) {
	for seed := range int64(50) {
		heroes := []app.Hero{classHero("rogue", 20)}
		heroes[0].Level, heroes[0].Dex = 2, 3
		monsters := []app.Monster{testMonster("A", 100)}

		takeTurn(t, heroes, &monsters, seed)
		if !HasStatus(heroes[0].Creature, st.StatusHidden) || effectiveStats(heroes[0].Creature, heroes[0].Stats).Dex != 5 {
			t.Fatalf("expected to be hidden with +2 Dex, got %+v", heroes[0].Statuses)
		}
		takeTurn(t, heroes, &monsters, seed)
		// Crit (3*2 + 2) plus Dex 3 + level 2, whatever the dice say.
		if lost := 100 - monsters[0].HP; lost != 13 {
			t.Fatalf("seed %d: expected 13 damage, got %d", seed, lost)
		}
		if HasStatus(heroes[0].Creature, st.StatusHidden) {
			t.Fatal("expected the attack to end hiding")
		}
	}
}

func TestHealingAbilities(t *testing.T) {
	monsters := []app.Monster{testMonster("A", 500)}

	cleric := []app.Hero{classHero("cleric", 20), testHero("Fine", 12), testHero("Hurt", 6), testHero("Worse", 3), testHero("Dead", 0)}
	cleric[0].Hel = 2
	if _, ready := readyAbility(cleric[:2], 0, monsters); ready {
		t.Error("expected exactly 40% missing not to trigger healing touch")
	}
	takeTurn(t, cleric, &monsters, 1)
	if got := cleric[3].HP - 3; got < 4 || got > 7 {
		t.Errorf("expected 1 + 2 + 1d4 healing, got %d", got)
	}
	if cleric[2].HP != 6 || cleric[4].HP != 0 {
		t.Error("expected only the most hurt hero to be healed")
	}

	druid := []app.Hero{classHero("druid", 20), testHero("Hurt", 10), testHero("Scratched", 19), testHero("Dead", 0)}
	if _, ready := readyAbility(druid[:1], 0, monsters); ready {
		t.Error("expected no group heal at full health")
	}
	takeTurn(t, druid, &monsters, 1)
	if got := druid[1].HP - 10; got < 2 || got > 5 {
		t.Errorf("expected 1 + 1d4 healing, got %d", got)
	}
	if druid[2].HP != 20 || druid[3].HP != 0 {
		t.Errorf("expected healing to cap at max and skip the dead, got %d and %d", druid[2].HP, druid[3].HP)
	}
}

func TestGuardProtectsWeakest(t *testing.T) {
	monsters := []app.Monster{testMonster("A", 500)}
	heroes := []app.Hero{classHero("guard", 10), testHero("Strong", 15), testHero("Weak", 4), testHero("Dead", 0)}
	takeTurn(t, heroes, &monsters, 1)
	if guardOf(heroes, 2) != 0 {
		t.Error("expected the guard to protect the weakest living hero")
	}
	if _, ready := readyAbility(heroes, 0, monsters); ready {
		t.Error("expected no second guard while one is active")
	}
	if _, ready := readyAbility([]app.Hero{classHero("guard", 10)}, 0, monsters); ready {
		t.Error("expected a lone guard to have nobody to protect")
	}
}
