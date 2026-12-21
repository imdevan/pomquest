package sacred_texts

import (
	"math/rand"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/app"
)

// GenerateRecruit rolls a random level 1 hero from the class catalog.
func GenerateRecruit(r *rand.Rand) app.Hero {
	catalog := app.ClassCatalog()
	arch := catalog[r.Intn(len(catalog))]
	return app.Hero{
		Creature: app.Creature{
			Noun: app.Noun{
				Name: GenerateCharacterNameWithRand(r),
				Icon: arch.Icon(icon.ModeNerdFont),
			},
			HP:     arch.HP,
			MaxHP:  arch.HP,
			Attack: arch.Attack,
			Armor:  arch.Armor,
		},
		Class:  arch.Name,
		Level:  1,
		Status: "Healthy",
		Stats:  arch.Stats,
	}
}

// FillPartyToPath recruits random heroes into every empty or fallen slot of the
// active party so a new quest always starts with a full party.
// It returns the number of heroes recruited.
func FillPartyToPath(dbPath string, r *rand.Rand) (int, error) {
	party, err := app.LoadActivePartyFromPath(dbPath)
	if err != nil {
		return 0, err
	}
	maxSize := party.MaxPartySize
	if maxSize <= 0 {
		maxSize = 1
	}

	recruited := 0
	for i := 0; i < maxSize; i++ {
		if i < len(party.Heroes) && isAlive(party.Heroes[i]) {
			continue
		}
		if err := app.SaveRecruitedHeroToPath(dbPath, i, GenerateRecruit(r)); err != nil {
			return recruited, err
		}
		recruited++
	}
	return recruited, nil
}

func isAlive(h app.Hero) bool {
	return !h.IsDead && (h.HP > 0 || h.MaxHP == 0)
}
