package questing

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/sacred_texts"
)

// Every class uses its ability at some point while questing.
func TestEveryClassUsesItsAbility(t *testing.T) {
	for _, class := range sacred_texts.ClassCatalog() {
		t.Run(class.Name, func(t *testing.T) {
			m := NewModelWithDBPath(domain.DefaultConfig(), filepath.Join(t.TempDir(), "abilities.db"))
			m.DBPath = "" // no saves
			m.CharDelay = 0
			hero := func(name string, hp int) app.Hero {
				return app.Hero{Creature: app.Creature{Noun: app.Noun{Name: name}, HP: hp, MaxHP: 200, Attack: 3},
					Class: "none", Level: 1, IsDead: hp == 0}
			}
			m.partyHeroes = []app.Hero{hero("Caster", 200), hero("Hurt", 100), hero("Fallen", 0)}
			m.partyHeroes[0].Class = class.Name
			m.partyHeroes[0].Stats = class.Stats

			def, _ := sacred_texts.GetClassAbility(class.Name)
			for range 500 {
				m.advanceDungeonCycle()
				if strings.Contains(strings.Join(m.LogMessages, "\n"), "uses "+def.Name+"!") {
					// Play on, to be sure the fight continues afterwards.
					room := m.CurrentRoom
					for range 2000 {
						m.advanceDungeonCycle()
						if m.CurrentRoom > room || m.DungeonState == "Defeat" {
							return
						}
					}
					t.Fatalf("combat stalled in state %s", m.DungeonState)
				}
			}
			t.Fatalf("%s was never used", def.Name)
		})
	}
}
