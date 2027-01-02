package questing

import (
	"fmt"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/dungeon"
	"github.com/pomquest/internal/ui"
)

// recordFelled adds the monsters in before that have died to the floor's
// tally. Combat drops dead monsters from the active ones right after announcing
// their death, so each is counted once, however it died.
func (m *Model) recordFelled(before []app.Monster) {
	if len(m.ActiveMonsters) >= len(before) {
		return
	}
	for _, mon := range before {
		if mon.HP <= 0 {
			m.floor.AddFelled(mon)
		}
	}
}

// NewFloorSummary summarizes what the party collected and felled on a floor.
func NewFloorSummary(theme ui.Theme, floor app.FloorSpoils, width, height int) SummaryComponent {
	var items, enemies []string
	if floor.Coins > 0 {
		items = append(items, fmt.Sprintf("%s %s", icon.GetNerdFont(icon.KeyCoin), app.FormatCoins(floor.Coins)))
	}
	if floor.Loot > 0 {
		items = append(items, fmt.Sprintf("%s loot x%d", icon.GetNerdFont(icon.KeyLoot), floor.Loot))
	}
	for _, f := range floor.Felled {
		enemies = append(enemies, fmt.Sprintf("%s x%d", dungeon.FormatEntityName(f.Name, f.Icon), f.Count))
	}
	return SummaryComponent{
		theme:   theme,
		heading: "🏆 Floor cleared",
		left:    summaryList{"Items collected", items},
		right:   summaryList{"Enemies felled", enemies},
		width:   width,
		height:  height,
	}
}
