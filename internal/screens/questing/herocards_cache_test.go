package questing

import (
	"path/filepath"
	"testing"

	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/ui"
)

func TestHeroCardsCache_MatchesUncachedRender(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := NewModelWithDBPath(cfg, filepath.Join(t.TempDir(), "cache.db"))
	if len(m.Heroes) == 0 {
		t.Fatal("expected default party heroes")
	}
	cache := &heroCardsCache{}
	rm := ui.NewResponsiveManager(DefaultContainerWidth)
	check := func(step string) {
		t.Helper()
		comp := NewHeroCardsComponent(m.Theme, m.Heroes, DefaultContainerWidth, rm)
		if got, want := cache.View(comp), comp.View(); got != want {
			t.Fatalf("%s: cached render differs from fresh render", step)
		}
	}

	check("first render")
	check("unchanged")

	// The model mutates hero cards in place; the cache must notice.
	m.Heroes[0].HP--
	check("hp change in place")

	m.Heroes[0].AnimState = ui.HeroAnimationState{Type: ui.AnimAttack, DamageText: "5"}
	check("animation start")

	m.Heroes[0].AnimState = ui.HeroAnimationState{Type: ui.AnimNone}
	check("animation end")

	m.Heroes[0].IsActive = !m.Heroes[0].IsActive
	check("active hero change")

	rm.SetWidth(60)
	check("responsive width change")

	m.Theme.Primary = "09"
	check("theme change")

	m.Heroes = m.Heroes[:len(m.Heroes)-1]
	check("hero removed")
}

func TestHeroCardsCache_ReusesRenderWhenUnchanged(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := NewModelWithDBPath(cfg, filepath.Join(t.TempDir(), "cache.db"))
	cache := &heroCardsCache{}
	comp := NewHeroCardsComponent(m.Theme, m.Heroes, DefaultContainerWidth, m.Responsive)

	cache.View(comp)
	cache.view = "sentinel"
	if got := cache.View(comp); got != "sentinel" {
		t.Fatalf("expected cached render to be reused, got a fresh render")
	}
}

func TestHeroCardsCache_NilRendersUncached(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := NewModelWithDBPath(cfg, filepath.Join(t.TempDir(), "cache.db"))
	comp := NewHeroCardsComponent(m.Theme, m.Heroes, DefaultContainerWidth, m.Responsive)
	var cache *heroCardsCache
	if cache.View(comp) != comp.View() {
		t.Fatal("nil cache should render the component directly")
	}
}
