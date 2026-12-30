package sacred_texts

// Ability keys, one per class.
const (
	AbilityDoubleAttack   = "double_attack"
	AbilityFireball       = "fireball"
	AbilityResurrect      = "resurrect"
	AbilityMarkEnemy      = "mark_enemy"
	AbilitySneak          = "sneak"
	AbilityHealingTouch   = "healing_touch"
	AbilityInspireTeam    = "inspire_team"
	AbilityViciousMockery = "vicious_mockery"
	AbilityGroupHeal      = "group_heal"
	AbilityRage           = "rage"
	AbilityTranquility    = "tranquility"
	AbilityGuard          = "guard"
)

// AbilityDef describes a class ability and how often it can be used. When a
// hero uses it and what it does is in dungeon/abilities.go.
type AbilityDef struct {
	Key   string
	Class string
	Name  string

	// Cooldown is how many of the hero's turns must pass between uses. It
	// shrinks by one for every LevelsPerTurn levels, if that is set.
	Cooldown      int
	LevelsPerTurn int

	CombatLimit int // uses per combat; 0 means no limit
	QuestLimit  int // uses per quest; 0 means no limit

	Status string // status effect the ability applies, if any
	Turns  int    // how long that effect lasts
}

// CooldownAt returns the cooldown for a hero of the given level.
func (d AbilityDef) CooldownAt(level int) int {
	if d.LevelsPerTurn == 0 {
		return d.Cooldown
	}
	return max(0, d.Cooldown-level/d.LevelsPerTurn)
}

var abilityCatalog = []AbilityDef{
	{Key: AbilityDoubleAttack, Class: "fighter", Name: "Double Attack", Cooldown: 10, LevelsPerTurn: 1},
	{Key: AbilityFireball, Class: "wizard", Name: "Fireball", Status: StatusOnFire, Turns: 3}, // + 1d4 turns
	{Key: AbilityResurrect, Class: "warlock", Name: "Resurrect", QuestLimit: 1},
	{Key: AbilityMarkEnemy, Class: "ranger", Name: "Mark Enemy", Cooldown: 9, Status: StatusMarked, Turns: 3},
	{Key: AbilitySneak, Class: "rogue", Name: "Sneak", Cooldown: 5, LevelsPerTurn: 2, Status: StatusHidden},
	{Key: AbilityHealingTouch, Class: "cleric", Name: "Healing Touch", Cooldown: 4},
	{Key: AbilityInspireTeam, Class: "paladin", Name: "Inspire Team", Cooldown: 10, CombatLimit: 2, Status: StatusInspired, Turns: 3},
	{Key: AbilityViciousMockery, Class: "bard", Name: "Vicious Mockery", Cooldown: 7, Status: StatusMockery, Turns: 3},
	{Key: AbilityGroupHeal, Class: "druid", Name: "Group Heal", Cooldown: 6},
	{Key: AbilityRage, Class: "barbarian", Name: "Rage", Cooldown: 10, LevelsPerTurn: 3, Status: StatusEnraged, Turns: 3},
	{Key: AbilityTranquility, Class: "monk", Name: "Tranquility", Status: StatusHarmony, Turns: 3},
	{Key: AbilityGuard, Class: "guard", Name: "Guard", Status: StatusGuarding},
}

// GetClassAbility looks up the ability of a class.
func GetClassAbility(class string) (AbilityDef, bool) {
	for _, def := range abilityCatalog {
		if def.Class == class {
			return def, true
		}
	}
	return AbilityDef{}, false
}
