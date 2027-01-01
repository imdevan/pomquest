package questing

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/pomquest/internal/adapters/icon"
	"github.com/pomquest/internal/adapters/mouse"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/dungeon"
	"github.com/pomquest/internal/ui"
)

const (
	// floorContinueZoneID is the zone MenuComponent gives the continue button.
	floorContinueZoneID = "floor_continue_item_0"
	// minMenuButtonHeight is the smallest summary that fits the menu button.
	// Shorter ones get a one row button.
	minMenuButtonHeight = 8
	// minTallButtonHeight is the smallest summary that also fits blank rows
	// inside the button.
	minTallButtonHeight = 12
	summaryColumnGap    = 4
	// maxSummaryColumnWidth caps the two lists, so they stay near each other.
	maxSummaryColumnWidth = 30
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

// FloorSummaryComponent renders what the party collected and felled on a
// floor, with a continue button, in the space of the log.
type FloorSummaryComponent struct {
	theme  ui.Theme
	floor  app.FloorSpoils
	width  int
	height int
}

func NewFloorSummaryComponent(theme ui.Theme, floor app.FloorSpoils, width, height int) FloorSummaryComponent {
	return FloorSummaryComponent{theme: theme, floor: floor, width: width, height: height}
}

func (c FloorSummaryComponent) itemLines() []string {
	var lines []string
	if c.floor.Coins > 0 {
		lines = append(lines, fmt.Sprintf("%s %s", icon.GetNerdFont(icon.KeyCoin), app.FormatCoins(c.floor.Coins)))
	}
	if c.floor.Loot > 0 {
		lines = append(lines, fmt.Sprintf("%s loot x%d", icon.GetNerdFont(icon.KeyLoot), c.floor.Loot))
	}
	return lines
}

func (c FloorSummaryComponent) enemyLines() []string {
	var lines []string
	for _, f := range c.floor.Felled {
		lines = append(lines, fmt.Sprintf("%s x%d", dungeon.FormatEntityName(f.Name, f.Icon), f.Count))
	}
	return lines
}

// column renders a titled list in at most rows rows.
func (c FloorSummaryComponent) column(title string, lines []string, width, rows int) string {
	if len(lines) == 0 {
		lines = []string{"none"}
	}
	if fit := max(1, rows-1); len(lines) > fit {
		hidden := len(lines) - fit + 1
		lines = append(lines[:fit-1:fit-1], fmt.Sprintf("+%d more", hidden))
	}
	line := lipgloss.NewStyle().Inline(true).MaxWidth(width)
	out := []string{line.Bold(true).Foreground(c.theme.Primary).Render(title)}
	for _, l := range lines {
		out = append(out, line.Foreground(c.theme.Text).Render(l))
	}
	return lipgloss.NewStyle().Width(width).Render(strings.Join(out, "\n"))
}

// columnWidth is the width of each of the two lists.
func (c FloorSummaryComponent) columnWidth() int {
	return min(maxSummaryColumnWidth, max(1, (c.width-summaryColumnGap)/2))
}

// button renders the continue button, active, in the style of the home menu and
// as wide as the lists.
func (c FloorSummaryComponent) button() string {
	if c.height < minMenuButtonHeight {
		return mouse.Mark(floorContinueZoneID, lipgloss.NewStyle().Padding(0, 2).Bold(true).
			Foreground(c.theme.Text).Background(c.theme.Border).Render("Continue"))
	}
	menu := ui.NewMenuComponent(c.theme, []string{"Continue"}, 0)
	menu.IDPrefix = "floor_continue"
	menu.Width = min(2*c.columnWidth()+summaryColumnGap, c.width-2) // the shadow takes 2 columns
	menu.Align = lipgloss.Center
	if c.height >= minTallButtonHeight {
		menu.PaddingY = 1
	}
	return menu.View()
}

func (c FloorSummaryComponent) View() string {
	button := c.button()
	items, enemies := c.itemLines(), c.enemyLines()

	// The heading and button always show. Long lists are cut to fit, and the
	// blank rows around them go first.
	avail := max(2, c.height-1-lipgloss.Height(button))
	natural := 1 + max(1, len(items), len(enemies))
	blanks := min(2, max(0, avail-natural))
	if blanks == 0 && avail >= 4 {
		blanks = 1
	}
	rows := min(natural, avail-blanks)

	colWidth := c.columnWidth()
	lists := lipgloss.JoinHorizontal(lipgloss.Top,
		c.column("Items collected", items, colWidth, rows),
		strings.Repeat(" ", summaryColumnGap),
		c.column("Enemies felled", enemies, colWidth, rows),
	)

	heading := lipgloss.NewStyle().Bold(true).Foreground(c.theme.Headings).Render("🏆 Floor cleared")

	parts := []string{heading}
	if blanks == 2 {
		parts = append(parts, "")
	}
	parts = append(parts, lists)
	if blanks >= 1 {
		parts = append(parts, "")
	}
	summary := lipgloss.JoinVertical(lipgloss.Center, parts...)

	// The button sits on the bottom rows, where the log would end.
	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.Place(c.width, c.height-lipgloss.Height(button), lipgloss.Center, lipgloss.Center, summary),
		lipgloss.PlaceHorizontal(c.width, lipgloss.Center, button),
	)
}
