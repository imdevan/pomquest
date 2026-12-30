package dungeon

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/sacred_texts"
)

// Combatant represents an entity (Hero or Monster) participating in combat turn cycle.
type Combatant struct {
	IsHero     bool
	HeroIdx    int
	MonsterIdx int
	Dexterity  int
	Name       string
}

// TurnResult captures the output of executing a single combat turn cycle sub-phase step.
type TurnResult struct {
	ActiveHeroIdx int
	DungeonState  string
	ActionLogs    []string
	QueueReset    bool
}

const partyDefeatedLog = "💀 THE PARTY HAS BEEN DEFEATED! All heroes have fallen."

// TurnCycleState tracks sub-phase progress for the active combat turn step.
type TurnCycleState struct {
	StepPhase   int // 0: declaration, 1: roll, 2: target_reaction, 3: target_roll, 4: resolution, 5: death_declaration, 6: ability
	AtkD1       int
	AtkD2       int
	AtkMod      int
	AtkTotal    int
	IsCritMiss  bool
	IsCritHit   bool
	IsMiss      bool
	DefD        int
	DefStatVal  int
	DefTotal    int
	IsDodge     bool
	Blocked     bool
	Dmg         int
	TargetSlain bool

	// TargetHeroIdx is the hero a monster is attacking. It is chosen in the
	// declaration phase and stays fixed until the attack is finished.
	TargetHeroIdx int

	// AbilityUsed is set once the hero has used their ability this turn.
	AbilityUsed bool
	// ExtraAttack is set while the hero has another attack left this turn.
	ExtraAttack bool
}

// FormatEntityName prepends the entity icon to its name if not already present.
func FormatEntityName(name string, iconStr string) string {
	name = strings.TrimSpace(name)
	if iconStr == "" {
		return name
	}
	if strings.HasPrefix(name, iconStr) {
		return name
	}
	return iconStr + " " + name
}

// BuildTurn constructs a DEX-sorted turn queue of living heroes and monsters.
func BuildTurn(heroes []app.Hero, monsters []app.Monster, rng *rand.Rand) []Combatant {
	var queue []Combatant

	for i, h := range heroes {
		if !h.IsDead && h.HP > 0 {
			queue = append(queue, Combatant{
				IsHero:    true,
				HeroIdx:   i,
				Dexterity: effectiveStats(h.Creature, h.Stats).Dex,
				Name:      h.Name,
			})
		}
	}

	for i, mon := range monsters {
		if mon.HP > 0 {
			queue = append(queue, Combatant{
				IsHero:     false,
				MonsterIdx: i,
				Dexterity:  effectiveStats(mon.Creature, mon.Stats).Dex,
				Name:       mon.Name,
			})
		}
	}

	if len(queue) == 0 {
		return queue
	}

	// Sort by Dex descending with RNG tie-breaking
	for i := 0; i < len(queue); i++ {
		for j := i + 1; j < len(queue); j++ {
			if queue[j].Dexterity > queue[i].Dexterity || (queue[j].Dexterity == queue[i].Dexterity && rng != nil && rng.Intn(2) == 0) {
				queue[i], queue[j] = queue[j], queue[i]
			}
		}
	}

	return queue
}

// HasLivingHeroes returns true if at least one hero in the slice is alive.
func HasLivingHeroes(heroes []app.Hero) bool {
	for _, h := range heroes {
		if !h.IsDead && h.HP > 0 {
			return true
		}
	}
	return false
}

// unexpectedTargetPct is the percent chance that a monster ignores its target
// priority and attacks a random other living hero.
const unexpectedTargetPct = 20

// chooseTargetHero returns the index of the hero a monster attacks, or -1 if
// every hero is dead. The monster normally attacks the living hero that best
// matches prio, with ties going to party order.
func chooseTargetHero(heroes []app.Hero, prio string, rng *rand.Rand) int {
	preferred := -1
	var others []int
	for i, h := range heroes {
		if h.IsDead || h.HP <= 0 {
			continue
		}
		switch {
		case preferred == -1:
			preferred = i
		case targetScore(h, prio) > targetScore(heroes[preferred], prio):
			others = append(others, preferred)
			preferred = i
		default:
			others = append(others, i)
		}
	}

	if len(others) > 0 && rng.Intn(100) < unexpectedTargetPct {
		return others[rng.Intn(len(others))]
	}
	return preferred
}

// targetScore rates how well a hero matches a target priority; higher is better.
func targetScore(h app.Hero, prio string) int {
	stats := effectiveStats(h.Creature, h.Stats)
	switch prio {
	case app.TargetPrioInt:
		return stats.Int
	case app.TargetPrioDex:
		return stats.Dex
	case app.TargetPrioLowestHP:
		return -h.HP
	default:
		return stats.Con
	}
}

// ExecuteCombatTurnCycle executes a single sub-phase step for the current combatant in the cycle queue.
func ExecuteCombatTurnCycle(
	queue *[]Combatant,
	currentIdx *int,
	stepPhase *int,
	state *TurnCycleState,
	heroes []app.Hero,
	monsters *[]app.Monster,
	rng *rand.Rand,
) TurnResult {
	res := TurnResult{
		ActiveHeroIdx: -1,
		DungeonState:  "Fighting",
	}

	if queue == nil || len(*queue) == 0 || currentIdx == nil || *currentIdx >= len(*queue) {
		return res
	}

	if rng == nil {
		rng = rand.New(rand.NewSource(1))
	}
	if stepPhase == nil {
		dummy := 0
		stepPhase = &dummy
	}
	if state == nil {
		state = &TurnCycleState{}
	}

	combatant := (*queue)[*currentIdx]

	// The attacker and defender, whichever side each is on.
	var subject, target *app.Creature
	var targetStats app.Stats
	var subjectDisp, targetDisp, guardLog string

	skipTurn := func() {
		*currentIdx++
		*stepPhase = 0
		*state = TurnCycleState{}
	}

	if combatant.IsHero {
		if combatant.HeroIdx >= len(heroes) {
			return res
		}
		hero := &heroes[combatant.HeroIdx]
		if !isAlive(*hero) {
			skipTurn()
			return res
		}

		res.ActiveHeroIdx = combatant.HeroIdx

		if len(*monsters) == 0 {
			res.DungeonState = "Victory"
			return res
		}

		targetMon := &(*monsters)[heroTargetIdx(*monsters)]
		subject, target = &hero.Creature, &targetMon.Creature
		targetStats = effectiveStats(targetMon.Creature, targetMon.Stats)
		subjectDisp, targetDisp = heroDisplayName(*hero), monsterDisplayName(*targetMon)
	} else {
		if combatant.MonsterIdx >= len(*monsters) || (*monsters)[combatant.MonsterIdx].HP <= 0 {
			skipTurn()
			return res
		}
		activeMonster := &(*monsters)[combatant.MonsterIdx]
		subjectDisp = monsterDisplayName(*activeMonster)

		if *stepPhase == 0 {
			targetIdx := chooseTargetHero(heroes, activeMonster.TargetPrio, rng)
			if targetIdx == -1 {
				res.DungeonState = "Defeat"
				res.ActionLogs = append(res.ActionLogs, partyDefeatedLog)
				return res
			}
			targetDisp = heroDisplayName(heroes[targetIdx])
			state.TargetHeroIdx = targetIdx
			if guardIdx := guardOf(heroes, targetIdx); guardIdx >= 0 {
				state.TargetHeroIdx = guardIdx
				guardLog = fmt.Sprintf("%s steps in to guard %s", heroDisplayName(heroes[guardIdx]), targetDisp)
			}
		} else {
			targetDisp = heroDisplayName(heroes[state.TargetHeroIdx])
		}

		targetHero := &heroes[state.TargetHeroIdx]
		subject, target = &activeMonster.Creature, &targetHero.Creature
		targetStats = effectiveStats(targetHero.Creature, targetHero.Stats)
	}

	// finishTurn ends the subject's turn: status effects tick, guards that can't
	// go on end, and any death restarts the turn queue.
	finishTurn := func(targetSlain bool) {
		if state.ExtraAttack && subject.HP > 0 {
			if living := livingMonsters(*monsters); len(living) > 0 {
				if targetSlain {
					// A death restarts the queue, but this hero's turn comes first.
					*monsters = living
					*queue = []Combatant{combatant}
					*currentIdx = 0
				}
				*stepPhase = 0
				*state = TurnCycleState{AbilityUsed: true}
				return
			}
		}

		if combatant.IsHero && !state.AbilityUsed {
			ability := &heroes[combatant.HeroIdx].Ability
			ability.Cooldown = max(0, ability.Cooldown-1)
		}
		res.ActionLogs = append(res.ActionLogs, tickStatuses(subject, subjectDisp, rng)...)
		subjectDied := subject.HP <= 0
		if subjectDied {
			res.ActionLogs = append(res.ActionLogs, deathLog(subjectDisp))
		}
		markDeadHeroes(heroes)
		res.ActionLogs = append(res.ActionLogs, breakGuards(heroes)...)

		if !targetSlain && !subjectDied {
			skipTurn()
			return
		}

		*monsters = livingMonsters(*monsters)
		*queue = nil
		*currentIdx = 0
		*stepPhase = 0
		*state = TurnCycleState{}
		res.QueueReset = true

		if !HasLivingHeroes(heroes) {
			res.DungeonState = "Defeat"
			res.ActionLogs = append(res.ActionLogs, partyDefeatedLog)
		} else if len(*monsters) == 0 {
			res.DungeonState = "Victory"
		}
	}

	switch *stepPhase {
	case 0: // Declaration phase: subject attacks target, or a hero uses their ability
		if combatant.IsHero && !state.AbilityUsed {
			if def, ready := readyAbility(heroes, combatant.HeroIdx, *monsters); ready {
				res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("%s uses %s!", subjectDisp, def.Name))
				state.AbilityUsed = true
				spendAbility(&heroes[combatant.HeroIdx], def)
				if def.Key != sacred_texts.AbilityDoubleAttack {
					*stepPhase = 6
					return res
				}
				state.ExtraAttack = true
			}
		}
		res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("%s attacks %s", subjectDisp, targetDisp))
		if guardLog != "" {
			res.ActionLogs = append(res.ActionLogs, guardLog)
		}
		*stepPhase = 1

	case 1: // Roll phase: subject rolls 1d6 + 1d6 + atk_mod = total_atk 󰓥
		d1 := rng.Intn(6) + 1
		d2 := rng.Intn(6) + 1
		atkRollSum := d1 + d2
		atkMod := subject.Attack
		rollMult := modsOf(*subject).attackRoll

		atkTotal := scale(atkRollSum+atkMod, rollMult)
		state.AtkD1 = d1
		state.AtkD2 = d2
		state.AtkMod = atkMod
		state.AtkTotal = atkTotal

		atkIcon := icon.GetNerdFont(icon.KeyAttack)
		d1Icon := icon.GetD6Icon(d1, icon.ModeNerdFont)
		d2Icon := icon.GetD6Icon(d2, icon.ModeNerdFont)
		atkExpr := sumExpr(fmt.Sprintf("%s + %s", d1Icon, d2Icon), atkMod)
		if rollMult != 1 {
			atkExpr = "(" + atkExpr + ")" + multExpr(rollMult)
		}
		res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("%s rolls %s = %d %s", subjectDisp, atkExpr, atkTotal, atkIcon))

		if combatant.IsHero && HasStatus(*subject, sacred_texts.StatusHidden) {
			// An attack from hiding always crits, and adds Dex to the damage.
			dex := effectiveStats(*subject, heroes[combatant.HeroIdx].Stats).Dex
			removeStatus(subject, sacred_texts.StatusHidden)
			res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("%s leaps out of hiding!", subjectDisp))
			state.IsCritHit = true
			state.Dmg = subject.Attack*2 + 2 + max(0, dex)
			*stepPhase = 4
		} else if d1 == 1 && d2 == 1 {
			// Critical miss: the recoil lands in the resolution phase
			state.IsCritMiss = true
			state.IsMiss = true
			*stepPhase = 4
		} else if d1 == 6 && d2 == 6 {
			// Critical hit
			state.IsCritHit = true
			state.Dmg = subject.Attack*2 + 2
			*stepPhase = 4
		} else if atkRollSum <= 4 {
			// Normal miss
			state.IsMiss = true
			*stepPhase = 4
		} else {
			*stepPhase = 2
		}

	case 2: // Target reaction phase: target attempts to block or dodge
		defStat := max(targetStats.Con, targetStats.Wil)
		dodgeStat := max(targetStats.Dex, targetStats.Sur)

		isDodge := dodgeStat > defStat
		if !isDodge && dodgeStat == defStat {
			isDodge = rng.Intn(2) == 0
		}
		state.IsDodge = isDodge

		reactionType := "block"
		if isDodge {
			reactionType = "dodge"
		}
		res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("%s attempts to %s", targetDisp, reactionType))
		*stepPhase = 3

	case 3: // Target roll phase: target rolls DC / defense total
		defD := rng.Intn(6) + 1
		state.DefD = defD

		bestDefStat := max(targetStats.Con, targetStats.Wil)
		defIcon := icon.GetNerdFont(icon.KeyBlock)
		if state.IsDodge {
			bestDefStat = max(targetStats.Dex, targetStats.Sur)
			defIcon = icon.GetNerdFont(icon.KeyDodge)
		}
		state.DefStatVal = bestDefStat

		// Blocks and dodges are ability checks, so they take both modifiers.
		mods := modsOf(*target)
		defTotal := scale(defD+bestDefStat, mods.check) + mods.defenseRollMod
		state.DefTotal = defTotal

		defExpr := sumExpr(icon.GetD6Icon(defD, icon.ModeNerdFont), bestDefStat)
		if mods.check != 1 {
			defExpr = "(" + defExpr + ")" + multExpr(mods.check)
		}
		if mods.defenseRollMod != 0 {
			defExpr = sumExpr(defExpr, mods.defenseRollMod)
		}
		res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("%s rolls %s = %d %s", targetDisp, defExpr, defTotal, defIcon))

		rawDmg := max(1, subject.Attack)
		if defTotal >= state.AtkTotal {
			state.Blocked = true
		} else if defTotal <= state.AtkTotal/2 {
			state.Dmg = rawDmg
		} else {
			state.Dmg = max(1, rawDmg/2)
		}
		*stepPhase = 4

	case 4: // Resolution phase: subject hits target for X dmg or misses/blocked
		switch {
		case state.IsCritMiss:
			dmg := scaleDamage(1, modsOf(*subject).damageTaken)
			subject.HP = max(0, subject.HP-dmg)
			res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("💥 CRITICAL MISS! %s stumbles and takes %d recoil dmg!", subjectDisp, dmg))
			finishTurn(false)

		case state.IsMiss:
			res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("%s attacks %s, but misses!", subjectDisp, targetDisp))
			finishTurn(false)

		case state.Blocked:
			actionType := "blocks"
			if state.IsDodge {
				actionType = "dodges"
			}
			res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("%s %s the attack!", targetDisp, actionType))
			finishTurn(false)

		default:
			state.Dmg = scaleDamage(state.Dmg, modsOf(*subject).damageDealt*modsOf(*target).damageTaken)
			target.HP = max(0, target.HP-state.Dmg)
			markDeadHeroes(heroes)
			if state.IsCritHit {
				res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("⚡ CRITICAL HIT! %s strikes for %d max dmg!", subjectDisp, state.Dmg))
			} else {
				res.ActionLogs = append(res.ActionLogs, fmt.Sprintf("%s hits %s for %d dmg!", subjectDisp, targetDisp, state.Dmg))
			}
			if target.HP <= 0 {
				state.TargetSlain = true
				*stepPhase = 5
			} else {
				finishTurn(false)
			}
		}

	case 5: // Death announcement phase: optional target is slain
		res.ActionLogs = append(res.ActionLogs, deathLog(targetDisp))
		finishTurn(true)

	case 6: // Ability phase: the declared ability takes effect
		def, _ := sacred_texts.GetClassAbility(heroes[combatant.HeroIdx].Class)
		res.ActionLogs = append(res.ActionLogs, useAbility(def, heroes, combatant.HeroIdx, *monsters, rng)...)
		finishTurn(false)
	}

	return res
}

func deathLog(name string) string { return fmt.Sprintf("💀 %s dies 😵", name) }

// sumExpr appends a signed modifier to a roll expression.
func sumExpr(expr string, mod int) string {
	if mod >= 0 {
		return fmt.Sprintf("%s + %d", expr, mod)
	}
	return fmt.Sprintf("%s - %d", expr, -mod)
}

// markDeadHeroes updates heroes whose HP has run out.
func markDeadHeroes(heroes []app.Hero) {
	for i := range heroes {
		if h := &heroes[i]; h.HP <= 0 && !h.IsDead {
			h.HP = 0
			h.IsDead = true
			h.Status = "Dead"
			// Guards are left for breakGuards, which also frees the other hero.
			h.Statuses = slices.DeleteFunc(h.Statuses, func(e app.StatusEffect) bool {
				return e.Key != sacred_texts.StatusGuarding && e.Key != sacred_texts.StatusGuarded
			})
		}
	}
}

// livingMonsters returns the monsters that still have HP, in a new slice.
func livingMonsters(monsters []app.Monster) []app.Monster {
	living := make([]app.Monster, 0, len(monsters))
	for _, m := range monsters {
		if m.HP > 0 {
			living = append(living, m)
		}
	}
	return living
}
