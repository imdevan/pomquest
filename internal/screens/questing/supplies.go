package questing

import "github.com/pomquest/internal/ui"

// SuppliesComponent wraps ui.PartyCardComponent rendering party card table.
type SuppliesComponent struct {
	theme      ui.Theme
	data       ui.PartyCardData
	width      int
	responsive *ui.ResponsiveManager
}

func NewSuppliesComponent(theme ui.Theme, data ui.PartyCardData, width int, responsive ...*ui.ResponsiveManager) SuppliesComponent {
	if width <= 0 {
		width = DefaultContainerWidth
	}
	var rm *ui.ResponsiveManager
	if len(responsive) > 0 && responsive[0] != nil {
		rm = responsive[0]
	} else {
		rm = ui.NewResponsiveManager(width)
	}
	return SuppliesComponent{
		theme:      theme,
		data:       data,
		width:      width,
		responsive: rm,
	}
}

func (c SuppliesComponent) View() string {
	return ui.NewPartyCardComponent(c.theme, c.data, c.width, c.responsive).View()
}

// suppliesCache remembers the last supplies card render. The card is drawn on
// every frame, including each typewriter tick, but its table only changes when
// the supplies, the theme, or the width changes.
type suppliesCache struct {
	valid   bool
	theme   ui.Theme
	width   int
	rmWidth int
	data    ui.PartyCardData
	view    string
}

// View renders c, or returns the previous render when its inputs are unchanged.
// A nil cache renders without caching.
func (sc *suppliesCache) View(c SuppliesComponent) string {
	if sc == nil {
		return c.View()
	}
	rmWidth := -1
	if c.responsive != nil {
		rmWidth = c.responsive.Width()
	}
	if sc.valid && sc.theme == c.theme && sc.width == c.width && sc.rmWidth == rmWidth && sc.data == c.data {
		return sc.view
	}
	sc.view = c.View()
	sc.theme, sc.width, sc.rmWidth, sc.data = c.theme, c.width, rmWidth, c.data
	sc.valid = true
	return sc.view
}
