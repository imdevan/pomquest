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
