package ui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Place positions content in a width x height box, producing the same output
// as lipgloss.Place with its default (unstyled) whitespace.
//
// lipgloss.Place measures every line three times (once in PlaceHorizontal's
// getLines, once per line while padding, once more in PlaceVertical). Width
// measurement is grapheme-aware and dominates render time, and screens call
// Place on every frame, so this version measures each line only once.
func Place(width, height int, hPos, vPos lipgloss.Position, content string) string {
	lines := strings.Split(content, "\n")
	widths := make([]int, len(lines))
	contentWidth := 0
	for i, l := range lines {
		w := ansi.StringWidth(l)
		widths[i] = w
		if w > contentWidth {
			contentWidth = w
		}
	}

	// Horizontal placement.
	if gap := width - contentWidth; gap > 0 {
		var b strings.Builder
		b.Grow(len(content) + len(lines)*gap)
		for i, l := range lines {
			totalGap := gap + contentWidth - widths[i]
			var left, right int
			switch hPos {
			case lipgloss.Left:
				right = totalGap
			case lipgloss.Right:
				left = totalGap
			default:
				split := int(math.Round(float64(totalGap) * float64(hPos)))
				left = totalGap - split
				right = totalGap - left
			}
			b.WriteString(strings.Repeat(" ", left))
			b.WriteString(l)
			b.WriteString(strings.Repeat(" ", right))
			if i < len(lines)-1 {
				b.WriteByte('\n')
			}
		}
		content = b.String()
		contentWidth = width
	}

	// Vertical placement.
	gap := height - len(lines)
	if gap <= 0 {
		return content
	}
	emptyLine := strings.Repeat(" ", contentWidth)
	var b strings.Builder
	b.Grow(len(content) + gap*(contentWidth+1))
	switch vPos {
	case lipgloss.Top:
		b.WriteString(content)
		b.WriteByte('\n')
		for i := 0; i < gap; i++ {
			b.WriteString(emptyLine)
			if i < gap-1 {
				b.WriteByte('\n')
			}
		}
	case lipgloss.Bottom:
		b.WriteString(strings.Repeat(emptyLine+"\n", gap))
		b.WriteString(content)
	default:
		split := int(math.Round(float64(gap) * float64(vPos)))
		top := gap - split
		bottom := gap - top
		b.WriteString(strings.Repeat(emptyLine+"\n", top))
		b.WriteString(content)
		for i := 0; i < bottom; i++ {
			b.WriteByte('\n')
			b.WriteString(emptyLine)
		}
	}
	return b.String()
}
