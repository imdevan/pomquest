package questing

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/ui"
)

func TestQuestContainerComponent(t *testing.T) {
	cfg := domain.DefaultConfig()
	theme := ui.ThemeFromConfig(cfg)

	c := NewQuestContainerComponent(theme, 96)

	if c.Width != 96 {
		t.Errorf("expected container width to be 96, got %d", c.Width)
	}

	section1 := "Section 1 Content"
	section2 := "Section 2 Content"

	view := c.Render(section1, section2)

	if !strings.Contains(view, section1) {
		t.Errorf("expected container view to contain section1, got:\n%s", view)
	}
	if !strings.Contains(view, section2) {
		t.Errorf("expected container view to contain section2, got:\n%s", view)
	}
}

func TestQuestContainerComponent_SmallScreenUnsupported(t *testing.T) {
	cfg := domain.DefaultConfig()
	theme := ui.ThemeFromConfig(cfg)

	rmSM := ui.NewResponsiveManager(50)
	c := NewQuestContainerComponent(theme, 50, rmSM)

	view := c.Render("Section 1 Content")

	if !strings.Contains(view, "terminal width is not currently") {
		t.Errorf("expected container view on SM breakpoint to display unsupported width message, got:\n%s", view)
	}
	// Verify border characters exist
	if !strings.Contains(view, "╭") && !strings.Contains(view, "─") {
		t.Errorf("expected container view to render full pane border, got:\n%s", view)
	}
}

func TestQuestContainerComponent_FourSectionsSpacing(t *testing.T) {
	cfg := domain.DefaultConfig()
	theme := ui.ThemeFromConfig(cfg)
	c := NewQuestContainerComponent(theme, 96)

	s0 := "Quest Log Section"
	s1 := "Hero Card Section"
	s2 := "Party Card Section"
	s3 := "Quest Summary Section"

	view := c.Render(s0, s1, s2, s3)

	rawView := s0 + "\n\n" + s1 + "\n" + s2 + "\n\n" + s3
	lines := strings.Split(view, "\n")
	var trimmedLines []string
	for _, l := range lines {
		trimmedLines = append(trimmedLines, strings.TrimSpace(l))
	}
	compactView := strings.Join(trimmedLines, "\n")

	if !strings.Contains(compactView, rawView) {
		t.Errorf("expected 4-section view layout to match:\n%s\ngot:\n%s", rawView, compactView)
	}
}


// The container pads with ui.PadRightToWidth instead of a lipgloss Width
// style; real questing sections must render exactly as the lipgloss style did.
func TestQuestContainerComponent_MatchesLipglossWidthStyle(t *testing.T) {
	cfg := domain.DefaultConfig()
	m := NewModelWithDBPath(cfg, filepath.Join(t.TempDir(), "container.db"))
	for i := 0; i < 20; i++ {
		m.LogMessages = append(m.LogMessages, fmt.Sprintf("⚔️ Hero %d strikes the goblin for %d damage!", i, i))
	}

	for _, width := range []int{60, 80, DefaultContainerWidth} {
		m.SetDimensions(width, 50)
		containerWidth := min(DefaultContainerWidth, m.Responsive.Width())
		sections := []string{
			NewLogComponent(m.Theme, m.LogTitle, m.ProgressData.Destination, "Room #1", m.displayLogMessages(), containerWidth, m.Height, 0).View(),
			NewHeroCardsComponent(m.Theme, m.Heroes, containerWidth, m.Responsive).View(),
			NewSuppliesComponent(m.Theme, m.Supplies, containerWidth, m.Responsive).View(),
			NewTimerComponent(m.Theme, m.ProgressData, containerWidth, m.Responsive).View(),
		}

		c := NewQuestContainerComponent(m.Theme, containerWidth, m.Responsive)
		got := c.Render(sections...)

		var sb strings.Builder
		for i, s := range sections {
			sb.WriteString(s)
			if i < len(sections)-1 {
				if i == 1 {
					sb.WriteString("\n")
				} else {
					sb.WriteString("\n\n")
				}
			}
		}
		want := lipgloss.NewStyle().Width(containerWidth).Align(lipgloss.Left).Render(sb.String())
		if got != want {
			t.Fatalf("width %d: container output differs from lipgloss width style", width)
		}
	}
}
