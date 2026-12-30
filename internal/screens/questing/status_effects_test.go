package questing

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/dungeon"
	"github.com/pomquest/internal/sacred_texts"
	"github.com/pomquest/internal/ui"
)

func TestStatusEffectsOnHeroCards(t *testing.T) {
	m := NewModelWithDBPath(domain.DefaultConfig(), filepath.Join(t.TempDir(), "status.db"))
	m.CharDelay = 0
	badge := icon.GetNerdFont(icon.KeyStatusOnFire) + "9"

	dungeon.ApplyStatus(&m.partyHeroes[0].Creature, sacred_texts.StatusOnFire, 9)
	dungeon.StartGuard(m.partyHeroes, 0, 1)
	m.refreshStatusBadges()
	if !strings.Contains(m.view(), badge) {
		t.Errorf("expected badge %q on a hero card", badge)
	}

	// Clearing the room ends the guard but not the fire.
	m.ActiveMonsters = []app.Monster{}
	m.DungeonState = "Victory"
	m.advanceDungeonCycle()
	if m.Heroes[0].Effects != badge || m.Heroes[1].Effects != "" {
		t.Errorf("unexpected badges after combat: %q, %q", m.Heroes[0].Effects, m.Heroes[1].Effects)
	}
}

func TestBurnAnimation(t *testing.T) {
	m := NewModelWithDBPath(domain.DefaultConfig(), filepath.Join(t.TempDir(), "burn.db"))
	m.triggerAnimationFromLog("x " + m.Heroes[0].Name + " burns for 2 dmg!")
	if a := m.Heroes[0].AnimState; a.Type != ui.AnimTakeDamage || a.DamageText != "2" {
		t.Errorf("unexpected animation %+v", a)
	}
}

func TestStatusEffectsSavedWithQuest(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "status_save.db")
	db, err := app.InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = app.CloseDB(dbPath) })
	for i, name := range []string{"Bram", "Cole"} {
		if _, err := app.SetPartySize(db, 2); err != nil {
			t.Fatalf("party size: %v", err)
		}
		hero := app.Hero{Creature: app.Creature{Noun: app.Noun{Name: name}, HP: 8, MaxHP: 8}, Class: "fighter", Level: 1}
		if err := app.ReplaceOrAddHeroInParty(db, i, hero); err != nil {
			t.Fatalf("add hero: %v", err)
		}
	}

	m := NewModelWithDBPath(domain.DefaultConfig(), dbPath)
	dungeon.ApplyStatus(&m.partyHeroes[0].Creature, sacred_texts.StatusOnFire, 3)
	dungeon.StartGuard(m.partyHeroes, 0, 1)
	m.partyHeroes[0].Ability = app.AbilityUse{Cooldown: 4, QuestUses: 1}
	m.partyHeroes[1].Statuses = append(m.partyHeroes[1].Statuses, app.StatusEffect{Key: sacred_texts.StatusHidden, Power: 2})
	m.saveCurrentState()
	if len(m.partyHeroes[0].Statuses) != 2 {
		t.Error("expected saving to leave the running quest's effects alone")
	}

	resumed := NewModelWithDBPath(domain.DefaultConfig(), dbPath)
	got := resumed.partyHeroes[0].Statuses
	if len(got) != 1 || got[0].Key != sacred_texts.StatusOnFire || got[0].Turns != 3 {
		t.Errorf("expected only on_fire x3 to be restored, got %+v", got)
	}
	if got := resumed.partyHeroes[1].Statuses; len(got) != 1 || got[0].Key != sacred_texts.StatusHidden || got[0].Power != 2 {
		t.Errorf("expected hidden but no guard to be restored, got %+v", got)
	}
	if got := resumed.partyHeroes[0].Ability; got != (app.AbilityUse{Cooldown: 4, QuestUses: 1}) {
		t.Errorf("expected the ability cooldown to be restored, got %+v", got)
	}
	if want := icon.GetNerdFont(icon.KeyStatusOnFire) + "3"; resumed.Heroes[0].Effects != want {
		t.Errorf("expected badge %q right after resuming, got %q", want, resumed.Heroes[0].Effects)
	}

	if err := app.ResetHeroesForQuestToPath(dbPath); err != nil {
		t.Fatalf("clear statuses: %v", err)
	}
	if fresh := NewModelWithDBPath(domain.DefaultConfig(), dbPath); len(fresh.partyHeroes[0].Statuses) != 0 || fresh.partyHeroes[0].Ability != (app.AbilityUse{}) {
		t.Errorf("expected a new quest to start clean, got %+v", fresh.partyHeroes[0])
	}
}
