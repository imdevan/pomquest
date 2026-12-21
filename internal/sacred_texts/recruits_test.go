package sacred_texts

import (
	"math/rand"
	"path/filepath"
	"testing"

	"github.com/pomquest/internal/app"
)

func TestGenerateRecruit(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 50; i++ {
		h := GenerateRecruit(r)
		arch := app.GetClassArchetype(h.Class)
		if arch.Name != h.Class {
			t.Fatalf("unknown class %q", h.Class)
		}
		if h.Name == "" || h.Icon == "" {
			t.Fatalf("expected name and icon, got %+v", h)
		}
		if h.HP != arch.HP || h.MaxHP != arch.HP || h.Level != 1 || h.IsDead {
			t.Fatalf("expected fresh level 1 %s, got %+v", h.Class, h)
		}
	}
}

func TestFillPartyToPath(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "fill.db")
	db, err := app.InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	party, err := app.LoadOrCreateActiveParty(db)
	if err != nil {
		t.Fatalf("load party: %v", err)
	}
	party.MaxPartySize = 3
	if err := app.SaveParty(db, party); err != nil {
		t.Fatalf("save party: %v", err)
	}

	alive := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: "Keeper"}, HP: 5, MaxHP: 5}, Class: "fighter"}
	dead := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: "Fallen"}, HP: 0, MaxHP: 5}, Class: "rogue", IsDead: true}
	if err := app.ReplaceOrAddHeroInParty(db, 0, alive); err != nil {
		t.Fatal(err)
	}
	if err := app.ReplaceOrAddHeroInParty(db, 1, dead); err != nil {
		t.Fatal(err)
	}

	n, err := FillPartyToPath(dbPath, rand.New(rand.NewSource(7)))
	if err != nil {
		t.Fatalf("FillPartyToPath: %v", err)
	}
	if n != 2 {
		t.Fatalf("expected 2 recruits (1 fallen + 1 empty), got %d", n)
	}

	got, _ := app.LoadActivePartyFromPath(dbPath)
	if len(got.Heroes) != 3 {
		t.Fatalf("expected 3 heroes, got %d", len(got.Heroes))
	}
	if got.Heroes[0].Name != "Keeper" {
		t.Errorf("expected living hero kept in slot 0, got %q", got.Heroes[0].Name)
	}
	for i, h := range got.Heroes {
		if h.IsDead || h.HP <= 0 {
			t.Errorf("slot %d not alive after fill: %+v", i, h)
		}
	}

	// Already full: no further recruits.
	if n, _ := FillPartyToPath(dbPath, rand.New(rand.NewSource(8))); n != 0 {
		t.Errorf("expected 0 recruits for a full party, got %d", n)
	}
}
