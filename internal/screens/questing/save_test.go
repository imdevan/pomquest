package questing

import (
	"math/rand"
	"path/filepath"
	"testing"

	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/sacred_texts"
)

// 6.7 saveCurrentState only writes coins/loot, never wiping the rest of the party row.
func TestSaveCurrentState_KeepsPartyColumns(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "save_keeps_party.db")
	db, err := app.InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = app.CloseDB(dbPath) })

	party, err := app.LoadOrCreateActiveParty(db)
	if err != nil {
		t.Fatalf("load party: %v", err)
	}
	party.MaxPartySize = 3
	party.FoodLbs = 250
	party.Oxen = 4
	party.Diet = "heavy"
	party.Pace = "slow"
	party.Potions = 2
	if err := app.SaveParty(db, party); err != nil {
		t.Fatalf("save party: %v", err)
	}
	hero := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: "Bram"}, HP: 8, MaxHP: 8}, Class: "fighter", Level: 1}
	if err := app.ReplaceOrAddHeroInParty(db, 0, hero); err != nil {
		t.Fatalf("add hero: %v", err)
	}

	m := NewModelWithDBPath(domain.DefaultConfig(), dbPath)
	m.Supplies.Coins += 42
	m.Supplies.Loot = 5
	m.partyHeroes[0].HP = 3
	m.saveCurrentState()

	got, err := app.LoadOrCreateActiveParty(db)
	if err != nil {
		t.Fatalf("reload party: %v", err)
	}
	if got.MaxPartySize != 3 || got.FoodLbs != 250 || got.Oxen != 4 || got.Diet != "heavy" || got.Pace != "slow" || got.Potions != 2 {
		t.Fatalf("party columns changed by save: %+v", got)
	}
	if got.Coins != party.Coins+42 || got.Loot != 5 {
		t.Fatalf("coins/loot not saved: coins=%d loot=%d", got.Coins, got.Loot)
	}
	if len(got.Heroes) != 1 || got.Heroes[0].HP != 3 {
		t.Fatalf("hero hp not saved: %+v", got.Heroes)
	}

	// A second save from the same screen must still apply (UpdatedAt is advanced).
	m.partyHeroes[0].HP = 1
	m.saveCurrentState()
	got, _ = app.LoadOrCreateActiveParty(db)
	if got.Heroes[0].HP != 1 {
		t.Fatalf("second hero save skipped: hp=%d", got.Heroes[0].HP)
	}
}

// 6.8 a stale questing screen must not bring back a dead hero that a new quest replaced.
func TestSaveCurrentState_StaleModelDoesNotRestoreDeadHero(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "save_stale.db")
	db, err := app.InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = app.CloseDB(dbPath) })

	dead := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: "Fallen"}, HP: 0, MaxHP: 8}, Class: "rogue", Level: 2, Status: "Dead", IsDead: true}
	if err := app.ReplaceOrAddHeroInParty(db, 0, dead); err != nil {
		t.Fatalf("add hero: %v", err)
	}

	// Instance A: questing screen loaded with the dead party.
	stale := NewModelWithDBPath(domain.DefaultConfig(), dbPath)

	// Instance B: a new quest refills the party.
	if n, err := sacred_texts.FillPartyToPath(dbPath, rand.New(rand.NewSource(1))); err != nil || n != 1 {
		t.Fatalf("fill party: n=%d err=%v", n, err)
	}
	fresh, _ := app.LoadOrCreateActiveParty(db)
	recruit := fresh.Heroes[0]

	// Same name/class can be rolled; force the case the updated_at guard must catch.
	stale.partyHeroes[0].Name = recruit.Name
	stale.partyHeroes[0].Class = recruit.Class
	stale.saveCurrentState()

	got, _ := app.LoadOrCreateActiveParty(db)
	if len(got.Heroes) != 1 {
		t.Fatalf("expected 1 hero, got %d", len(got.Heroes))
	}
	h := got.Heroes[0]
	if h.IsDead || h.HP != recruit.HP || h.Name != recruit.Name {
		t.Fatalf("stale save overwrote recruit: %+v", h)
	}
	if got.CurrentPartySize != 1 {
		t.Fatalf("current party size = %d, want 1", got.CurrentPartySize)
	}
}
