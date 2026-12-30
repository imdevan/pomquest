package sacred_texts

import "testing"

func TestEveryClassHasAnAbility(t *testing.T) {
	for _, class := range ClassCatalog() {
		def, ok := GetClassAbility(class.Name)
		if !ok || def.Name == "" {
			t.Errorf("class %q has no ability", class.Name)
		}
		if _, known := GetStatusEffect(def.Status); def.Status != "" && !known {
			t.Errorf("%s applies unknown status %q", def.Key, def.Status)
		}
	}
	if _, ok := GetClassAbility("nope"); ok {
		t.Error("expected an unknown class to have no ability")
	}
}

func TestAbilityCooldownAt(t *testing.T) {
	for _, tc := range []struct {
		class       string
		level, want int
	}{
		{"fighter", 1, 9}, {"fighter", 4, 6}, {"fighter", 12, 0},
		{"rogue", 1, 5}, {"rogue", 5, 3},
		{"barbarian", 2, 10}, {"barbarian", 7, 8},
		{"ranger", 9, 9},
	} {
		def, _ := GetClassAbility(tc.class)
		if got := def.CooldownAt(tc.level); got != tc.want {
			t.Errorf("%s level %d: cooldown %d, want %d", tc.class, tc.level, got, tc.want)
		}
	}
}
