package questing

import (
	"path/filepath"
	"testing"

	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/ui"
)

func TestSuppliesCache_MatchesUncachedRender(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := NewModelWithDBPath(cfg, filepath.Join(t.TempDir(), "cache.db"))
	cache := &suppliesCache{}
	rm := ui.NewResponsiveManager(DefaultContainerWidth)
	width := DefaultContainerWidth
	check := func(step string) {
		t.Helper()
		comp := NewSuppliesComponent(m.Theme, m.Supplies, width, rm)
		if got, want := cache.View(comp), comp.View(); got != want {
			t.Fatalf("%s: cached render differs from fresh render", step)
		}
	}

	check("first render")
	check("unchanged")

	m.Supplies.Coins += 7
	check("coins change")

	m.Supplies.CurrentHP--
	check("hp change")

	rm.SetWidth(60)
	check("responsive width change")

	width = 60
	check("container width change")

	m.Theme.Primary = "09"
	check("theme change")
}

func TestSuppliesCache_ReusesRenderWhenUnchanged(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := NewModelWithDBPath(cfg, filepath.Join(t.TempDir(), "cache.db"))
	cache := &suppliesCache{}
	comp := NewSuppliesComponent(m.Theme, m.Supplies, DefaultContainerWidth, m.Responsive)

	cache.View(comp)
	cache.view = "sentinel"
	if got := cache.View(comp); got != "sentinel" {
		t.Fatalf("expected cached render to be reused, got a fresh render")
	}
}

func TestSuppliesCache_NilRendersUncached(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := NewModelWithDBPath(cfg, filepath.Join(t.TempDir(), "cache.db"))
	comp := NewSuppliesComponent(m.Theme, m.Supplies, DefaultContainerWidth, m.Responsive)
	var cache *suppliesCache
	if cache.View(comp) != comp.View() {
		t.Fatal("nil cache should render the component directly")
	}
}
