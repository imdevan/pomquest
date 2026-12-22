package ui

import (
	"math/rand"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func lipglossPadRight(width int, content string) string {
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Left).Render(content)
}

func TestPadRightToWidthMatchesLipgloss(t *testing.T) {
	styled := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Foreground(lipgloss.Color("#ff0000")).
		Padding(0, 1).
		Render("⚔️ Hero strikes!\n🛡 blocks\nok")
	contents := []string{
		"",
		"a",
		"short\na much longer line\nmid",
		"emoji 🏆 wide 🗺️\nx",
		"trailing   \n   leading",
		"tab\there\r\ncrlf",
		"\n\n",
		styled,
		styled + "\n\n" + styled,
		"this line is far too wide for a narrow box and must wrap",
	}
	for _, c := range contents {
		for _, w := range []int{-1, 0, 1, 5, 20, 40, 81} {
			if got, want := PadRightToWidth(w, c), lipglossPadRight(w, c); got != want {
				t.Fatalf("PadRightToWidth(%d, %q)\n got: %q\nwant: %q", w, c, got, want)
			}
		}
	}
}

func TestPadRightToWidthMatchesLipglossRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	pieces := []string{"a", "bc", " ", "  ", "⚔️", "🏆", "é", "中文", "\x1b[31mred\x1b[0m", "\n", "\t", "-", "word "}
	for n := 0; n < 3000; n++ {
		var content string
		for k := rng.Intn(16); k > 0; k-- {
			content += pieces[rng.Intn(len(pieces))]
		}
		w := rng.Intn(50)
		if got, want := PadRightToWidth(w, content), lipglossPadRight(w, content); got != want {
			t.Fatalf("PadRightToWidth(%d, %q)\n got: %q\nwant: %q", w, content, got, want)
		}
	}
}
