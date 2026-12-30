package sacred_texts

import (
	"fmt"
	"strings"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/app"
)

// Status effect keys, stored in app.StatusEffect.Key.
const (
	StatusOnFire     = "on_fire"
	StatusMarked     = "marked"
	StatusMockery    = "mockery"
	StatusVulnerable = "vulnerable"
	StatusInspired   = "inspired"
	StatusHarmony    = "harmony"
	StatusEnraged    = "enraged"
	StatusGuarded    = "guarded"
	StatusGuarding   = "guarding"
	StatusHidden     = "hidden"
)

// StatusDuration says what ends a status effect.
type StatusDuration int

const (
	// DurationTurns effects lose one turn after each of the bearer's turns.
	DurationTurns StatusDuration = iota
	// DurationCombat effects last until combat ends or the guard can't go on.
	DurationCombat
	// DurationAttack effects last until the bearer's next attack.
	DurationAttack
)

// StatusEffectDef describes what a status effect does to its bearer.
// A multiplier of 0 means "no change".
type StatusEffectDef struct {
	Key      string
	Name     string
	IconKey  icon.IconKey
	Duration StatusDuration

	TurnDamageDie   int       // bearer takes 1dN damage each turn
	DamageTakenMult float64   // damage the bearer receives
	DamageDealtMult float64   // damage the bearer deals
	AttackRollMult  float64   // the bearer's attack roll total
	CheckMult       float64   // the bearer's ability checks (block and dodge rolls)
	DefenseRollMod  int       // added to the bearer's block and dodge rolls
	StatBonus       app.Stats // added to the bearer's stats
}

// Icon returns the status icon from the central icon library.
func (d StatusEffectDef) Icon(mode ...icon.Mode) string {
	m := icon.ModeNerdFont
	if len(mode) > 0 {
		m = mode[0]
	}
	return icon.Get(d.IconKey, m)
}

var statusEffectCatalog = []StatusEffectDef{
	{Key: StatusOnFire, Name: "on fire", IconKey: icon.KeyStatusOnFire, TurnDamageDie: 2},
	{Key: StatusMarked, Name: "marked", IconKey: icon.KeyStatusMarked, DamageTakenMult: 1.5},
	{Key: StatusMockery, Name: "mocked", IconKey: icon.KeyStatusMockery, AttackRollMult: 0.75},
	{Key: StatusVulnerable, Name: "vulnerable", IconKey: icon.KeyStatusVulnerable, DamageTakenMult: 1.5},
	{Key: StatusInspired, Name: "inspired", IconKey: icon.KeyStatusInspired, DamageDealtMult: 1.5, CheckMult: 1.5},
	{Key: StatusHarmony, Name: "in harmony", IconKey: icon.KeyStatusHarmony, StatBonus: app.Stats{Dex: 2, Con: 2, Wil: 2, Int: 2}},
	{Key: StatusEnraged, Name: "enraged", IconKey: icon.KeyStatusEnraged, DamageDealtMult: 2, DamageTakenMult: 1.25, DefenseRollMod: -4},
	{Key: StatusGuarded, Name: "guarded", IconKey: icon.KeyStatusGuarded, Duration: DurationCombat},
	{Key: StatusGuarding, Name: "guarding", IconKey: icon.KeyStatusGuarding, Duration: DurationCombat},
	// Adds the effect's Power to Dex; the attack that ends it is a critical hit.
	{Key: StatusHidden, Name: "hidden", IconKey: icon.KeyStatusHidden, Duration: DurationAttack},
}

// StatusEffectCatalog returns every status effect in the book.
func StatusEffectCatalog() []StatusEffectDef {
	return append([]StatusEffectDef(nil), statusEffectCatalog...)
}

// GetStatusEffect looks up a status effect by key.
func GetStatusEffect(key string) (StatusEffectDef, bool) {
	for _, def := range statusEffectCatalog {
		if def.Key == key {
			return def, true
		}
	}
	return StatusEffectDef{}, false
}

// StatusBadges renders effects as space-separated icons, each followed by its
// remaining turns if it counts down.
func StatusBadges(effects []app.StatusEffect) string {
	var badges []string
	for _, e := range effects {
		def, ok := GetStatusEffect(e.Key)
		if !ok {
			continue
		}
		badge := def.Icon()
		if def.Duration == DurationTurns {
			badge += fmt.Sprint(e.Turns)
		}
		badges = append(badges, badge)
	}
	return strings.Join(badges, " ")
}
