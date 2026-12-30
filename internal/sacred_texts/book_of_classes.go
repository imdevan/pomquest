package sacred_texts

import (
	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/app"
)

// ClassArchetype defines standard RPG class stats, HP, armor, and combat attributes.
type ClassArchetype struct {
	Name   string
	HP     int
	Attack int
	Armor  int
	Stats  app.Stats
}

// Icon returns the class icon from the central icon library.
func (c ClassArchetype) Icon(mode ...icon.Mode) string {
	m := icon.ModeNerdFont
	if len(mode) > 0 {
		m = mode[0]
	}
	return icon.GetClassIcon(c.Name, m)
}

// ClassCatalog returns the standard predefined set of available RPG class archetypes.
// each class has 4 stat points spread over up to 4 stats (preferrably 2, depending on class flavor)
func ClassCatalog() []ClassArchetype {
	return []ClassArchetype{
		{Name: "fighter", HP: 20, Attack: 3, Armor: 2, Stats: app.Stats{Str: 2, Con: 2}},
		{Name: "wizard", HP: 16, Attack: 4, Armor: 0, Stats: app.Stats{Int: 3, Wil: 1}},
		{Name: "warlock", HP: 17, Attack: 3, Armor: 1, Stats: app.Stats{Cha: 2, Int: 2}},
		{Name: "ranger", HP: 18, Attack: 3, Armor: 1, Stats: app.Stats{Dex: 2, Sur: 2}},
		{Name: "rogue", HP: 18, Attack: 3, Armor: 0, Stats: app.Stats{Dex: 3, Luc: 1}},
		{Name: "cleric", HP: 19, Attack: 2, Armor: 2, Stats: app.Stats{Wil: 2, Hel: 2}},
		{Name: "paladin", HP: 20, Attack: 3, Armor: 3, Stats: app.Stats{Str: 2, Con: 1, Wil: 1}},
		{Name: "bard", HP: 18, Attack: 2, Armor: 1, Stats: app.Stats{Cha: 3, Luc: 1}},
		{Name: "druid", HP: 18, Attack: 2, Armor: 1, Stats: app.Stats{Sur: 2, Con: 2}},
		{Name: "barbarian", HP: 22, Attack: 4, Armor: 1, Stats: app.Stats{Str: 3, Con: 1}},
		{Name: "monk", HP: 19, Attack: 3, Armor: 1, Stats: app.Stats{Dex: 2, Wil: 2}},
		{Name: "guard", HP: 21, Attack: 2, Armor: 4, Stats: app.Stats{Con: 3, Str: 1}},
	}
}

// GetClassArchetype returns a ClassArchetype by name or default fighter if not found.
func GetClassArchetype(name string) ClassArchetype {
	catalog := ClassCatalog()
	for _, arch := range catalog {
		if arch.Name == name {
			return arch
		}
	}
	return catalog[0]
}
