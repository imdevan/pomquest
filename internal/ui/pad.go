package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// PadRightToWidth returns the same output as
// lipgloss.NewStyle().Width(width).Align(lipgloss.Left).Render(content).
//
// That style wraps the whole block and then measures every line again while
// padding it. When every line already fits (the usual case for a screen built
// from fixed-width components), wrapping changes nothing, so this measures
// each line once and pads it. Content with a line that is too wide falls back
// to lipgloss, which wraps it.
func PadRightToWidth(width int, content string) string {
	if width <= 0 {
		return lipgloss.NewStyle().Width(width).Align(lipgloss.Left).Render(content)
	}

	// lipgloss.Style.Render converts tabs and CRLF before measuring.
	s := strings.ReplaceAll(content, "\t", "    ")
	s = strings.ReplaceAll(s, "\r\n", "\n")

	lines := strings.Split(s, "\n")
	widths := make([]int, len(lines))
	total := 0
	for i, l := range lines {
		w := ansi.StringWidth(l)
		if w > width {
			return lipgloss.NewStyle().Width(width).Align(lipgloss.Left).Render(content)
		}
		widths[i] = w
		total += len(l) + width - w + 1
	}

	var b strings.Builder
	b.Grow(total)
	for i, l := range lines {
		b.WriteString(l)
		b.WriteString(strings.Repeat(" ", width-widths[i]))
		if i < len(lines)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
