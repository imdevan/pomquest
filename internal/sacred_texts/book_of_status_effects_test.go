package sacred_texts

import (
	"testing"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/app"
)

func TestStatusEffectCatalog(t *testing.T) {
	catalog := StatusEffectCatalog()
	if len(catalog) != 10 {
		t.Errorf("expected 10 status effects, got %d", len(catalog))
	}
	seen := map[string]bool{}
	for _, def := range catalog {
		if seen[def.Key] {
			t.Errorf("duplicate status %q", def.Key)
		}
		seen[def.Key] = true
		if def.Name == "" || def.Icon() == "" || def.Icon(icon.ModeEmoji) == "" {
			t.Errorf("status %q is missing a name or icon", def.Key)
		}
	}
	if _, ok := GetStatusEffect("nope"); ok {
		t.Error("expected an unknown status to be reported")
	}
}

func TestStatusBadges(t *testing.T) {
	got := StatusBadges([]app.StatusEffect{{Key: StatusOnFire, Turns: 3}, {Key: "nope"}, {Key: StatusGuarding}})
	want := icon.GetNerdFont(icon.KeyStatusOnFire) + "3 " + icon.GetNerdFont(icon.KeyStatusGuarding)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
