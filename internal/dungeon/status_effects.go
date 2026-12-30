package dungeon

import (
	"fmt"
	"math"
	"math/rand"
	"slices"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/sacred_texts"
)

// minGuardHP is the health below which a hero stops guarding.
const minGuardHP = 5

// ApplyStatus puts a turn-counted status effect on a creature. Applying an
// effect it already has keeps the longer of the two durations. It reports
// whether the effect was applied; guards are set with StartGuard instead.
func ApplyStatus(c *app.Creature, key string, turns int) bool {
	def, ok := sacred_texts.GetStatusEffect(key)
	if !ok || def.Duration != sacred_texts.DurationTurns || turns < 1 || c.HP <= 0 {
		return false
	}
	for i := range c.Statuses {
		if c.Statuses[i].Key == key {
			c.Statuses[i].Turns = max(c.Statuses[i].Turns, turns)
			return true
		}
	}
	c.Statuses = append(c.Statuses, app.StatusEffect{Key: key, Turns: turns})
	return true
}

// HasStatus reports whether a creature has the status effect.
func HasStatus(c app.Creature, key string) bool {
	return statusIndex(c, key) >= 0
}

func statusIndex(c app.Creature, key string) int {
	return slices.IndexFunc(c.Statuses, func(e app.StatusEffect) bool { return e.Key == key })
}

func removeStatus(c *app.Creature, key string) {
	c.Statuses = slices.DeleteFunc(c.Statuses, func(e app.StatusEffect) bool { return e.Key == key })
}

// StartGuard makes one hero take the attacks aimed at another. Each hero
// guards, or is guarded by, one hero at a time; a new guard replaces the old.
func StartGuard(heroes []app.Hero, guardIdx, guardedIdx int) bool {
	if guardIdx == guardedIdx || guardIdx < 0 || guardedIdx < 0 ||
		guardIdx >= len(heroes) || guardedIdx >= len(heroes) ||
		!canGuard(heroes[guardIdx]) || !isAlive(heroes[guardedIdx]) {
		return false
	}
	if i := statusIndex(heroes[guardIdx].Creature, sacred_texts.StatusGuarding); i >= 0 {
		endGuard(heroes, guardIdx, heroes[guardIdx].Statuses[i].PartnerIdx)
	}
	if i := statusIndex(heroes[guardedIdx].Creature, sacred_texts.StatusGuarded); i >= 0 {
		endGuard(heroes, heroes[guardedIdx].Statuses[i].PartnerIdx, guardedIdx)
	}
	guard, guarded := &heroes[guardIdx], &heroes[guardedIdx]
	guard.Statuses = append(guard.Statuses, app.StatusEffect{Key: sacred_texts.StatusGuarding, PartnerIdx: guardedIdx})
	guarded.Statuses = append(guarded.Statuses, app.StatusEffect{Key: sacred_texts.StatusGuarded, PartnerIdx: guardIdx})
	return true
}

func endGuard(heroes []app.Hero, guardIdx, guardedIdx int) {
	removeStatus(&heroes[guardIdx].Creature, sacred_texts.StatusGuarding)
	removeStatus(&heroes[guardedIdx].Creature, sacred_texts.StatusGuarded)
}

func isAlive(h app.Hero) bool { return !h.IsDead && h.HP > 0 }

func canGuard(h app.Hero) bool { return isAlive(h) && h.HP >= minGuardHP }

// guardOf returns the index of the hero guarding heroIdx, or -1.
func guardOf(heroes []app.Hero, heroIdx int) int {
	i := statusIndex(heroes[heroIdx].Creature, sacred_texts.StatusGuarded)
	if i < 0 {
		return -1
	}
	if guardIdx := heroes[heroIdx].Statuses[i].PartnerIdx; canGuard(heroes[guardIdx]) {
		return guardIdx
	}
	return -1
}

// breakGuards ends every guard whose guard is too hurt or whose ward is dead.
func breakGuards(heroes []app.Hero) []string {
	var logs []string
	for guardIdx := range heroes {
		i := statusIndex(heroes[guardIdx].Creature, sacred_texts.StatusGuarding)
		if i < 0 {
			continue
		}
		guardedIdx := heroes[guardIdx].Statuses[i].PartnerIdx
		if canGuard(heroes[guardIdx]) && isAlive(heroes[guardedIdx]) {
			continue
		}
		endGuard(heroes, guardIdx, guardedIdx)
		logs = append(logs, fmt.Sprintf("%s can no longer guard %s",
			heroDisplayName(heroes[guardIdx]), heroDisplayName(heroes[guardedIdx])))
	}
	return logs
}

// EndCombat removes the status effects that only last for one combat and
// resets how often abilities were used in it. Cooldowns carry over.
// Turn-counted effects carry over until they run out.
func EndCombat(heroes []app.Hero) {
	for i := range heroes {
		removeStatus(&heroes[i].Creature, sacred_texts.StatusGuarding)
		removeStatus(&heroes[i].Creature, sacred_texts.StatusGuarded)
		heroes[i].Ability.CombatUses = 0
	}
}

// statusMods is the combined result of all of a creature's status effects.
type statusMods struct {
	damageTaken    float64
	damageDealt    float64
	attackRoll     float64
	check          float64
	defenseRollMod int
}

func modsOf(c app.Creature) statusMods {
	m := statusMods{damageTaken: 1, damageDealt: 1, attackRoll: 1, check: 1}
	combine := func(total *float64, mult float64) {
		if mult != 0 {
			*total *= mult
		}
	}
	for _, e := range c.Statuses {
		def, _ := sacred_texts.GetStatusEffect(e.Key)
		combine(&m.damageTaken, def.DamageTakenMult)
		combine(&m.damageDealt, def.DamageDealtMult)
		combine(&m.attackRoll, def.AttackRollMult)
		combine(&m.check, def.CheckMult)
		m.defenseRollMod += def.DefenseRollMod
	}
	return m
}

// effectiveStats adds a creature's status bonuses to the stats used in combat.
func effectiveStats(c app.Creature, s app.Stats) app.Stats {
	for _, e := range c.Statuses {
		def, _ := sacred_texts.GetStatusEffect(e.Key)
		b := def.StatBonus
		s.Str += b.Str
		s.Dex += b.Dex
		s.Cha += b.Cha
		s.Sur += b.Sur
		s.Con += b.Con
		s.Wil += b.Wil
		s.Int += b.Int
		s.Per += b.Per
		s.Hel += b.Hel
		s.Luc += b.Luc
		if e.Key == sacred_texts.StatusHidden {
			s.Dex += e.Power
		}
	}
	return s
}

// scale multiplies v and rounds to the nearest whole number, halves up.
func scale(v int, mult float64) int {
	return int(math.Floor(float64(v)*mult + 0.5))
}

// scaleDamage is scale, except that a hit always does at least 1 damage.
func scaleDamage(dmg int, mult float64) int {
	return max(1, scale(dmg, mult))
}

// multExpr shows a roll multiplier in the log, or nothing if it has no effect.
func multExpr(mult float64) string {
	if mult == 1 {
		return ""
	}
	return fmt.Sprintf(" x%g", mult)
}

// tickStatuses runs at the end of a creature's turn: it deals per-turn damage
// and counts every turn-based effect down by one.
func tickStatuses(c *app.Creature, name string, rng *rand.Rand) []string {
	if c.HP <= 0 {
		return nil
	}
	var logs []string
	damageTaken := modsOf(*c).damageTaken
	kept := make([]app.StatusEffect, 0, len(c.Statuses))
	for _, e := range c.Statuses {
		def, _ := sacred_texts.GetStatusEffect(e.Key)
		if def.TurnDamageDie > 0 && c.HP > 0 {
			dmg := scaleDamage(rng.Intn(def.TurnDamageDie)+1, damageTaken)
			c.HP = max(0, c.HP-dmg)
			logs = append(logs, fmt.Sprintf("%s %s burns for %d dmg!", def.Icon(), name, dmg))
		}
		if def.Duration == sacred_texts.DurationTurns {
			e.Turns--
			if e.Turns <= 0 {
				if c.HP > 0 {
					logs = append(logs, fmt.Sprintf("%s is no longer %s", name, def.Name))
				}
				continue
			}
		}
		kept = append(kept, e)
	}
	c.Statuses = kept
	return logs
}

func heroDisplayName(h app.Hero) string {
	iconStr := h.Icon
	if iconStr == "" {
		iconStr = icon.GetClassIcon(h.Class, icon.ModeNerdFont)
	}
	return FormatEntityName(h.Name, iconStr)
}

func monsterDisplayName(m app.Monster) string {
	iconStr := m.Icon
	if iconStr == "" {
		iconStr = "👾"
	}
	return FormatEntityName(m.Name, iconStr)
}
