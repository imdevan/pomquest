package sacred_texts

import "math/rand"

// RestTarget says who a rest encounter affects.
type RestTarget int

const (
	// RestTargetHero affects the hero the encounter happens to.
	RestTargetHero RestTarget = iota
	// RestTargetOther affects the second hero of an encounter between two.
	RestTargetOther
	// RestTargetBoth affects both heroes of an encounter between two.
	RestTargetBoth
	// RestTargetParty affects every living hero.
	RestTargetParty
)

// RestEncounterDef is something that may happen while the party rests. What it
// does to the heroes is carried out in dungeon/rest.go.
type RestEncounterDef struct {
	Key string
	// Text is the log line. {hero} and {other} stand for the heroes involved.
	Text   string
	Weight int // how common it is, relative to the other encounters
	Target RestTarget

	HealDie int    // targets recover 1dN health
	Status  string // turn-counted status effect given to the targets
	Turns   int    // how many combat turns that effect lasts
}

// NeedsOther reports whether the encounter takes place between two heroes.
func (d RestEncounterDef) NeedsOther() bool {
	return d.Target == RestTargetOther || d.Target == RestTargetBoth
}

// Sleeping and other small heals are the most common by far.
var restEncounterCatalog = []RestEncounterDef{
	{Key: "sleep", Text: "💤 {hero} sleeps soundly by the fire", Weight: 30, HealDie: 2},
	{Key: "nap", Text: "😴 {hero} dozes off against a warm rock", Weight: 20, HealDie: 2},
	{Key: "meal", Text: "🍲 {hero} finishes a bowl of hot stew", Weight: 15, HealDie: 2},
	{Key: "bandage", Text: "🩹 {hero} changes the bandages of {other}", Weight: 15, Target: RestTargetOther, HealDie: 3},
	{Key: "campfire_tale", Text: "🔥 {hero} tells a tale and the whole camp relaxes", Weight: 5, Target: RestTargetParty, HealDie: 1},

	{Key: "quiet", Text: "🌙 {hero} keeps watch. All is quiet", Weight: 8},

	{Key: "song", Text: "🎶 {hero} leads the camp in a marching song", Weight: 4, Target: RestTargetParty, Status: StatusInspired, Turns: 2},
	{Key: "meditate", Text: "🧘 {hero} and {other} meditate together", Weight: 5, Target: RestTargetBoth, Status: StatusHarmony, Turns: 3},
	{Key: "argument", Text: "💢 {hero} and {other} argue over the last ration", Weight: 4, Target: RestTargetBoth, Status: StatusEnraged, Turns: 2},
	{Key: "teasing", Text: "😏 {hero} will not stop teasing {other} about their snoring", Weight: 4, Target: RestTargetOther, Status: StatusMockery, Turns: 2},
	{Key: "nightmare", Text: "👻 {hero} wakes up shaking from a nightmare", Weight: 4, Status: StatusVulnerable, Turns: 2},
	{Key: "stray_ember", Text: "🏕️ {hero} rolls too close to the campfire", Weight: 2, Status: StatusOnFire, Turns: 2},
}

// RestEncounterCatalog returns every encounter in the book.
func RestEncounterCatalog() []RestEncounterDef {
	return append([]RestEncounterDef(nil), restEncounterCatalog...)
}

// PickRestEncounter picks a weighted random encounter for a party with the
// given number of living heroes. Encounters between two heroes need two.
func PickRestEncounter(livingHeroes int, rng *rand.Rand) RestEncounterDef {
	possible := func(d RestEncounterDef) bool { return livingHeroes >= 2 || !d.NeedsOther() }

	total := 0
	for _, d := range restEncounterCatalog {
		if possible(d) {
			total += d.Weight
		}
	}
	roll := rng.Intn(total)
	for _, d := range restEncounterCatalog {
		if !possible(d) {
			continue
		}
		if roll < d.Weight {
			return d
		}
		roll -= d.Weight
	}
	return restEncounterCatalog[0]
}
