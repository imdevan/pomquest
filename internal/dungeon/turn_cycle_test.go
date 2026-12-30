package dungeon

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/app"
)

func TestBuildTurn(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	heroes := []app.Hero{
		{Creature: app.Creature{Noun: app.Noun{Name: "Hero Fast"}, HP: 10, MaxHP: 10}, Stats: app.Stats{Dex: 5}},
		{Creature: app.Creature{Noun: app.Noun{Name: "Hero Slow"}, HP: 10, MaxHP: 10}, Stats: app.Stats{Dex: 1}},
		{Creature: app.Creature{Noun: app.Noun{Name: "Hero Dead"}, HP: 0, MaxHP: 10}, IsDead: true, Stats: app.Stats{Dex: 10}},
	}

	monsters := []app.Monster{
		{Creature: app.Creature{Noun: app.Noun{Name: "Monster Mid"}, HP: 8, MaxHP: 8}, Stats: app.Stats{Dex: 3}},
		{Creature: app.Creature{Noun: app.Noun{Name: "Monster Dead"}, HP: 0, MaxHP: 5}, Stats: app.Stats{Dex: 6}},
	}

	queue := BuildTurn(heroes, monsters, rng)

	if len(queue) != 3 {
		t.Fatalf("expected 3 living combatants in queue, got %d", len(queue))
	}

	// Order should be Hero Fast (Dex 5) -> Monster Mid (Dex 3) -> Hero Slow (Dex 1)
	if queue[0].Name != "Hero Fast" {
		t.Errorf("expected first combatant to be 'Hero Fast', got %q", queue[0].Name)
	}
	if queue[1].Name != "Monster Mid" {
		t.Errorf("expected second combatant to be 'Monster Mid', got %q", queue[1].Name)
	}
	if queue[2].Name != "Hero Slow" {
		t.Errorf("expected third combatant to be 'Hero Slow', got %q", queue[2].Name)
	}
}

func TestExecuteCombatTurnCycle_HeroAttack(t *testing.T) {
	rng := rand.New(rand.NewSource(1))

	heroes := []app.Hero{
		{Creature: app.Creature{Noun: app.Noun{Name: "Fighter"}, HP: 10, MaxHP: 10, Attack: 3}, Class: "Fighter", Stats: app.Stats{Dex: 4}},
	}

	monsters := []app.Monster{
		{Creature: app.Creature{Noun: app.Noun{Name: "Goblin", Icon: "👺"}, HP: 5, MaxHP: 5, Armor: 1}, Stats: app.Stats{Dex: 2}},
	}

	queue := BuildTurn(heroes, monsters, rng)
	currentIdx := 0
	stepPhase := 0
	state := TurnCycleState{}

	// Phase 0: Declaration
	res0 := ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
	if len(res0.ActionLogs) == 0 || !strings.Contains(res0.ActionLogs[0], "attacks") {
		t.Errorf("expected declaration log containing 'attacks', got: %v", res0.ActionLogs)
	}

	// Phase 1: Roll
	res1 := ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
	if len(res1.ActionLogs) == 0 || !strings.Contains(res1.ActionLogs[0], "rolls") {
		t.Errorf("expected roll log containing 'rolls', got: %v", res1.ActionLogs)
	}
}

func TestExecuteCombatTurnCycle_SlayMonster(t *testing.T) {
	rng := rand.New(rand.NewSource(2))

	heroes := []app.Hero{
		{Creature: app.Creature{Noun: app.Noun{Name: "Hero"}, HP: 10, MaxHP: 10, Attack: 100}, Class: "Fighter", Stats: app.Stats{Dex: 10}},
	}

	monsters := []app.Monster{
		{Creature: app.Creature{Noun: app.Noun{Name: "Weak Goblin", Icon: "👺"}, HP: 1, MaxHP: 1}, Stats: app.Stats{Dex: 1}},
	}

	queue := BuildTurn(heroes, monsters, rng)
	currentIdx := 0
	stepPhase := 0
	state := TurnCycleState{}

	// Step through sub-phases until monster is slain
	var lastRes TurnResult
	for i := 0; i < 10; i++ {
		lastRes = ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
		if lastRes.QueueReset {
			break
		}
	}

	if len(monsters) != 0 {
		t.Errorf("expected monster to be slain and removed, remaining: %d", len(monsters))
	}
	if lastRes.DungeonState != "Victory" {
		t.Errorf("expected DungeonState 'Victory', got %q", lastRes.DungeonState)
	}
}

func TestTurnCyclePhasesAndIconography(t *testing.T) {
	rng := rand.New(rand.NewSource(10))

	heroes := []app.Hero{
		{
			Creature: app.Creature{
				Noun:   app.Noun{Name: "Arsel", Icon: "⚔️"},
				HP:     10,
				MaxHP:  10,
				Attack: 2,
			},
			Class: "Fighter",
			Stats: app.Stats{Dex: 5, Con: 2},
		},
	}

	monsters := []app.Monster{
		{
			Creature: app.Creature{
				Noun:   app.Noun{Name: "bat", Icon: "🦇"},
				HP:     2,
				MaxHP:  2,
				Attack: 1,
			},
			Stats: app.Stats{Dex: 1, Sur: 1, Con: 0},
		},
	}

	queue := BuildTurn(heroes, monsters, rng)
	currentIdx := 0
	stepPhase := 0
	state := TurnCycleState{}

	// Phase 0: declaration
	res0 := ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
	if len(res0.ActionLogs) == 0 || res0.ActionLogs[0] != "⚔️ Arsel attacks 🦇 bat" {
		t.Errorf("Phase 0 declaration log mismatch: got %v", res0.ActionLogs)
	}

	// Phase 1: roll
	res1 := ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
	if len(res1.ActionLogs) == 0 || !strings.HasPrefix(res1.ActionLogs[0], "⚔️ Arsel rolls ") {
		t.Errorf("Phase 1 roll log mismatch: got %v", res1.ActionLogs)
	}
	d1Icon := icon.GetD6Icon(state.AtkD1, icon.ModeNerdFont)
	d2Icon := icon.GetD6Icon(state.AtkD2, icon.ModeNerdFont)
	if !strings.Contains(res1.ActionLogs[0], d1Icon) || !strings.Contains(res1.ActionLogs[0], d2Icon) {
		t.Errorf("Phase 1 roll log missing D6 icons (%s, %s): got %s", d1Icon, d2Icon, res1.ActionLogs[0])
	}

	// Phase 2: target reaction (or phase 4 if miss/crit)
	if stepPhase == 2 {
		res2 := ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
		if len(res2.ActionLogs) == 0 || !strings.HasPrefix(res2.ActionLogs[0], "🦇 bat attempts to ") {
			t.Errorf("Phase 2 reaction log mismatch: got %v", res2.ActionLogs)
		}

		// Phase 3: target roll
		res3 := ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
		if len(res3.ActionLogs) == 0 || !strings.HasPrefix(res3.ActionLogs[0], "🦇 bat rolls ") {
			t.Errorf("Phase 3 target roll log mismatch: got %v", res3.ActionLogs)
		}
		defDIcon := icon.GetD6Icon(state.DefD, icon.ModeNerdFont)
		if !strings.Contains(res3.ActionLogs[0], defDIcon) {
			t.Errorf("Phase 3 target roll log missing D6 icon (%s): got %s", defDIcon, res3.ActionLogs[0])
		}
	}
}

func TestCriticalHitMissResolution(t *testing.T) {
	heroes := []app.Hero{
		{Creature: app.Creature{Noun: app.Noun{Name: "Arsel", Icon: "⚔️"}, HP: 10, MaxHP: 10, Attack: 3, Armor: 2}, Class: "Warrior", Stats: app.Stats{Dex: 5}},
	}
	monsters := []app.Monster{
		{Creature: app.Creature{Noun: app.Noun{Name: "bat", Icon: "🦇"}, HP: 10, MaxHP: 10, Attack: 2, Armor: 1}, Stats: app.Stats{Dex: 3}},
	}

	queue := []Combatant{
		{IsHero: true, HeroIdx: 0, Name: "Arsel", Dexterity: 5},
	}
	currentIdx := 0
	stepPhase := 4
	state := TurnCycleState{
		IsCritHit: true,
		Dmg:       8,
	}

	res := ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rand.New(rand.NewSource(1)))
	if len(res.ActionLogs) == 0 {
		t.Fatalf("expected action logs in phase 4 for critical hit")
	}

	critLog := res.ActionLogs[0]
	if !strings.Contains(critLog, "⚡ CRITICAL HIT!") {
		t.Errorf("expected resolution log to contain '⚡ CRITICAL HIT!', got: %s", critLog)
	}
	if strings.Contains(critLog, "hits") {
		t.Errorf("critical hit log should replace standard hits message, got: %s", critLog)
	}
}

// monsterTurn returns a queue holding a single monster attack.
func monsterTurn() ([]Combatant, []app.Monster) {
	return []Combatant{{IsHero: false, MonsterIdx: 0, Name: "Goblin"}},
		[]app.Monster{{Creature: app.Creature{Noun: app.Noun{Name: "Goblin", Icon: "👺"}, HP: 5, MaxHP: 5, Attack: 3}}}
}

func TestMonsterAttack_DefenderUsesOwnStats(t *testing.T) {
	heroes := []app.Hero{
		{Creature: app.Creature{Noun: app.Noun{Name: "Fallen"}, MaxHP: 10}, IsDead: true, Stats: app.Stats{Con: 9}},
		{Creature: app.Creature{Noun: app.Noun{Name: "Rogue"}, HP: 10, MaxHP: 10}, Stats: app.Stats{Dex: 4}},
	}
	queue, monsters := monsterTurn()
	rng := rand.New(rand.NewSource(1))
	currentIdx, stepPhase := 0, 0
	state := TurnCycleState{}

	ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
	if state.TargetHeroIdx != 1 {
		t.Fatalf("expected target hero 1, got %d", state.TargetHeroIdx)
	}

	// Skip the attack roll so the defense phases always run.
	stepPhase = 2
	state.AtkTotal = 10
	ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
	if !state.IsDodge {
		t.Error("expected the rogue to dodge using their own Dex")
	}
	ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
	if state.DefStatVal != 4 {
		t.Errorf("expected defense stat 4, got %d", state.DefStatVal)
	}
}

func TestMonsterAttack_AnnouncesSlainHero(t *testing.T) {
	for _, tc := range []struct {
		name       string
		survivorHP int
		wantState  string
	}{
		{"hero remains", 10, "Fighting"},
		{"last hero", 0, "Defeat"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			heroes := []app.Hero{
				{Creature: app.Creature{Noun: app.Noun{Name: "Victim"}, HP: 1, MaxHP: 10}},
				{Creature: app.Creature{Noun: app.Noun{Name: "Other"}, HP: tc.survivorHP, MaxHP: 10}, IsDead: tc.survivorHP == 0},
			}
			queue, monsters := monsterTurn()
			rng := rand.New(rand.NewSource(1))
			currentIdx, stepPhase := 0, 4
			state := TurnCycleState{Dmg: 3}

			ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)
			res := ExecuteCombatTurnCycle(&queue, &currentIdx, &stepPhase, &state, heroes, &monsters, rng)

			if len(res.ActionLogs) == 0 || !strings.Contains(res.ActionLogs[0], "Victim dies") {
				t.Errorf("expected death log for Victim, got %v", res.ActionLogs)
			}
			if res.DungeonState != tc.wantState {
				t.Errorf("expected state %q, got %q", tc.wantState, res.DungeonState)
			}
			defeatLogged := len(res.ActionLogs) == 2 && res.ActionLogs[1] == "💀 THE PARTY HAS BEEN DEFEATED! All heroes have fallen."
			if defeatLogged != (tc.wantState == "Defeat") {
				t.Errorf("unexpected defeat log presence: %v", res.ActionLogs)
			}
		})
	}
}

func TestChooseTargetHero(t *testing.T) {
	hero := func(hp int, stats app.Stats) app.Hero {
		return app.Hero{Creature: app.Creature{HP: hp, MaxHP: 20}, IsDead: hp == 0, Stats: stats}
	}
	heroes := []app.Hero{
		hero(0, app.Stats{Con: 9, Int: 9, Dex: 9}), // dead heroes are never chosen
		hero(10, app.Stats{Dex: 3}),
		hero(12, app.Stats{Con: 3}),
		hero(12, app.Stats{Int: 3}),
		hero(4, app.Stats{Con: 3}), // ties with hero 2 on Con
	}

	for _, tc := range []struct {
		prio string
		want int
	}{
		{app.TargetPrioTank, 2},
		{"", 2},
		{app.TargetPrioInt, 3},
		{app.TargetPrioDex, 1},
		{app.TargetPrioLowestHP, 4},
	} {
		t.Run("prio "+tc.prio, func(t *testing.T) {
			const rounds = 10000
			rng := rand.New(rand.NewSource(1))
			counts := make([]int, len(heroes))
			for range rounds {
				counts[chooseTargetHero(heroes, tc.prio, rng)]++
			}

			if counts[0] != 0 {
				t.Errorf("dead hero was targeted %d times", counts[0])
			}
			unexpectedPct := float64(rounds-counts[tc.want]) * 100 / rounds
			if unexpectedPct < unexpectedTargetPct-2 || unexpectedPct > unexpectedTargetPct+2 {
				t.Errorf("expected about %d%% unexpected targets, got %.1f%% (%v)", unexpectedTargetPct, unexpectedPct, counts)
			}
			for i := 1; i < len(heroes); i++ {
				if counts[i] == 0 {
					t.Errorf("living hero %d was never targeted", i)
				}
			}
		})
	}

	rng := rand.New(rand.NewSource(1))
	if got := chooseTargetHero(heroes[:1], app.TargetPrioTank, rng); got != -1 {
		t.Errorf("expected -1 with no living heroes, got %d", got)
	}
	for range 100 {
		if got := chooseTargetHero(heroes[:2], app.TargetPrioTank, rng); got != 1 {
			t.Fatalf("expected the only living hero, got %d", got)
		}
	}
}
