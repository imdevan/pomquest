package questing

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/pomquest/internal/adapters/mouse"
	"github.com/pomquest/internal/ui"
)

const (
	// summaryContinueZoneID is the zone MenuComponent gives the continue button.
	summaryContinueZoneID = "summary_continue_item_0"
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

// summaryList is a titled list on a summary.
type summaryList struct {
	title string
	lines []string
}

// SummaryComponent renders two lists under a heading, with a continue button,
// in the space of the log. It comes before the options at the end of a floor
// (floor_summary.go) or a rest (rest_summary.go).
type SummaryComponent struct {
	theme   ui.Theme
	heading string
	left    summaryList
	right   summaryList
	width   int
	height  int
}

// column renders a titled list in at most rows rows.
func (c SummaryComponent) column(list summaryList, width, rows int) string {
	lines := list.lines
	if len(lines) == 0 {
		lines = []string{"none"}
	}
	if fit := max(1, rows-1); len(lines) > fit {
		hidden := len(lines) - fit + 1
		lines = append(lines[:fit-1:fit-1], fmt.Sprintf("+%d more", hidden))
	}
	line := lipgloss.NewStyle().Inline(true).MaxWidth(width)
	out := []string{line.Bold(true).Foreground(c.theme.Primary).Render(list.title)}
	for _, l := range lines {
		out = append(out, line.Foreground(c.theme.Text).Render(l))
	}
	return lipgloss.NewStyle().Width(width).Render(strings.Join(out, "\n"))
}

// columnWidth is the width of each of the two lists.
func (c SummaryComponent) columnWidth() int {
	return min(maxSummaryColumnWidth, max(1, (c.width-summaryColumnGap)/2))
}

// button renders the continue button, active, in the style of the home menu and
// as wide as the lists.
func (c SummaryComponent) button() string {
	if c.height < minMenuButtonHeight {
		return mouse.Mark(summaryContinueZoneID, lipgloss.NewStyle().Padding(0, 2).Bold(true).
			Foreground(c.theme.Text).Background(c.theme.Border).Render("Continue"))
	}
	menu := ui.NewMenuComponent(c.theme, []string{"Continue"}, 0)
	menu.IDPrefix = "summary_continue"
	menu.Width = min(2*c.columnWidth()+summaryColumnGap, c.width-2) // the shadow takes 2 columns
	menu.Align = lipgloss.Center
	if c.height >= minTallButtonHeight {
		menu.PaddingY = 1
	}
	return menu.View()
}

func (c SummaryComponent) View() string {
	button := c.button()

	// The heading and button always show. Long lists are cut to fit, and the
	// blank rows around them go first.
	avail := max(2, c.height-1-lipgloss.Height(button))
	natural := 1 + max(1, len(c.left.lines), len(c.right.lines))
	blanks := min(2, max(0, avail-natural))
	if blanks == 0 && avail >= 4 {
		blanks = 1
	}
	rows := min(natural, avail-blanks)

	colWidth := c.columnWidth()
	lists := lipgloss.JoinHorizontal(lipgloss.Top,
		c.column(c.left, colWidth, rows),
		strings.Repeat(" ", summaryColumnGap),
		c.column(c.right, colWidth, rows),
	)

	heading := lipgloss.NewStyle().Bold(true).Foreground(c.theme.Headings).Render(c.heading)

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
