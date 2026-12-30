package dungeon

import (
	"fmt"
	"math/rand"
	"slices"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/sacred_texts"
)

// healThresholdPct is the health percentage below which a hero is hurt enough
// for a cleric to use healing touch (missing more than 40%).
const healThresholdPct = 60

// readyAbility returns the hero's class ability if it is off cooldown, within
// its limits, and its trigger is met.
func readyAbility(heroes []app.Hero, heroIdx int, monsters []app.Monster) (sacred_texts.AbilityDef, bool) {
	h := heroes[heroIdx]
	def, ok := sacred_texts.GetClassAbility(h.Class)
	if !ok || h.Ability.Cooldown > 0 ||
		(def.CombatLimit > 0 && h.Ability.CombatUses >= def.CombatLimit) ||
		(def.QuestLimit > 0 && h.Ability.QuestUses >= def.QuestLimit) {
		return def, false
	}
	return def, abilityTriggered(def, heroes, heroIdx, monsters)
}

// abilityTriggered reports whether using the ability now would be worthwhile.
func abilityTriggered(def sacred_texts.AbilityDef, heroes []app.Hero, heroIdx int, monsters []app.Monster) bool {
	monsterHas := func(m app.Monster) bool { return HasStatus(m.Creature, def.Status) }

	switch def.Key {
	case sacred_texts.AbilityFireball:
		return slices.ContainsFunc(monsters, func(m app.Monster) bool { return !monsterHas(m) })
	case sacred_texts.AbilityMarkEnemy:
		return !slices.ContainsFunc(monsters, monsterHas)
	case sacred_texts.AbilityResurrect:
		return fallenHero(heroes) >= 0
	case sacred_texts.AbilityHealingTouch:
		return mostHurtHero(heroes) >= 0
	case sacred_texts.AbilityGroupHeal:
		return slices.ContainsFunc(heroes, func(h app.Hero) bool { return isAlive(h) && h.HP < h.MaxHP })
	case sacred_texts.AbilitySneak, sacred_texts.AbilityTranquility:
		return !HasStatus(heroes[heroIdx].Creature, def.Status)
	case sacred_texts.AbilityGuard:
		anyGuarded := slices.ContainsFunc(heroes, func(h app.Hero) bool {
			return HasStatus(h.Creature, sacred_texts.StatusGuarded)
		})
		return !anyGuarded && canGuard(heroes[heroIdx]) && weakestOther(heroes, heroIdx) >= 0
	}
	return true
}

// spendAbility starts the ability's cooldown and counts the use.
func spendAbility(h *app.Hero, def sacred_texts.AbilityDef) {
	h.Ability.Cooldown = def.CooldownAt(h.Level)
	h.Ability.CombatUses++
	h.Ability.QuestUses++
}

// useAbility carries out an ability that replaces the hero's attack and
// returns what happened. Double attack is not handled here: it is two normal
// attacks, run by the turn cycle.
func useAbility(def sacred_texts.AbilityDef, heroes []app.Hero, heroIdx int, monsters []app.Monster, rng *rand.Rand) []string {
	hero := &heroes[heroIdx]
	heroName := heroDisplayName(*hero)
	var logs []string

	affect := func(c *app.Creature, name string, turns int) {
		applied := turns
		if c == &hero.Creature {
			applied++ // the hero's effects tick as this turn ends
		}
		if ApplyStatus(c, def.Status, applied) {
			status, _ := sacred_texts.GetStatusEffect(def.Status)
			logs = append(logs, fmt.Sprintf("%s %s is %s for %d turns", status.Icon(), name, status.Name, turns))
		}
	}
	affectMonsters := func(turns int) {
		for i := range monsters {
			affect(&monsters[i].Creature, monsterDisplayName(monsters[i]), turns)
		}
	}
	heal := func(h *app.Hero, amount int) {
		healed := min(amount, h.MaxHP-h.HP)
		if healed > 0 {
			h.HP += healed
			logs = append(logs, fmt.Sprintf("💚 %s recovers %d HP", heroDisplayName(*h), healed))
		}
	}
	d4 := func() int { return rng.Intn(4) + 1 }

	switch def.Key {
	case sacred_texts.AbilityFireball:
		affectMonsters(def.Turns + d4())

	case sacred_texts.AbilityViciousMockery:
		affectMonsters(def.Turns)

	case sacred_texts.AbilityMarkEnemy:
		biggest := 0
		for i := range monsters {
			if monsters[i].HP > monsters[biggest].HP {
				biggest = i
			}
		}
		affect(&monsters[biggest].Creature, monsterDisplayName(monsters[biggest]), def.Turns)

	case sacred_texts.AbilityResurrect:
		if i := fallenHero(heroes); i >= 0 {
			h := &heroes[i]
			h.IsDead = false
			h.Status = "Healthy"
			h.HP = max(1, h.MaxHP/2)
			logs = append(logs, fmt.Sprintf("✨ %s returns to life with %d HP!", heroDisplayName(*h), h.HP))
		}

	case sacred_texts.AbilitySneak:
		hero.Statuses = append(hero.Statuses, app.StatusEffect{Key: def.Status, Power: max(1, hero.Level)})
		status, _ := sacred_texts.GetStatusEffect(def.Status)
		logs = append(logs, fmt.Sprintf("%s %s is %s until their next attack", status.Icon(), heroName, status.Name))

	case sacred_texts.AbilityHealingTouch:
		if i := mostHurtHero(heroes); i >= 0 {
			hel := effectiveStats(hero.Creature, hero.Stats).Hel
			heal(&heroes[i], hero.Level+hel+d4())
		}

	case sacred_texts.AbilityGroupHeal:
		amount := hero.Level + d4()
		for i := range heroes {
			if isAlive(heroes[i]) {
				heal(&heroes[i], amount)
			}
		}

	case sacred_texts.AbilityInspireTeam:
		for i := range heroes {
			if isAlive(heroes[i]) {
				affect(&heroes[i].Creature, heroDisplayName(heroes[i]), def.Turns)
			}
		}

	case sacred_texts.AbilityRage, sacred_texts.AbilityTranquility:
		affect(&hero.Creature, heroName, def.Turns)

	case sacred_texts.AbilityGuard:
		if i := weakestOther(heroes, heroIdx); i >= 0 && StartGuard(heroes, heroIdx, i) {
			status, _ := sacred_texts.GetStatusEffect(def.Status)
			logs = append(logs, fmt.Sprintf("%s %s is guarding %s", status.Icon(), heroName, heroDisplayName(heroes[i])))
		}
	}
	return logs
}

// fallenHero returns the index of the first dead hero, or -1.
func fallenHero(heroes []app.Hero) int {
	return slices.IndexFunc(heroes, func(h app.Hero) bool { return !isAlive(h) })
}

// mostHurtHero returns the living hero with the lowest share of their health,
// or -1 if nobody is below healThresholdPct.
func mostHurtHero(heroes []app.Hero) int {
	best := -1
	for i, h := range heroes {
		if !isAlive(h) || h.HP*100 >= h.MaxHP*healThresholdPct {
			continue
		}
		if best < 0 || h.HP*heroes[best].MaxHP < heroes[best].HP*h.MaxHP {
			best = i
		}
	}
	return best
}

// weakestOther returns the living hero with the least HP other than heroIdx, or -1.
func weakestOther(heroes []app.Hero, heroIdx int) int {
	best := -1
	for i, h := range heroes {
		if i != heroIdx && isAlive(h) && (best < 0 || h.HP < heroes[best].HP) {
			best = i
		}
	}
	return best
}

// heroTargetIdx picks the monster heroes attack: a marked one, or else the first.
func heroTargetIdx(monsters []app.Monster) int {
	return max(0, slices.IndexFunc(monsters, func(m app.Monster) bool {
		return HasStatus(m.Creature, sacred_texts.StatusMarked)
	}))
}
