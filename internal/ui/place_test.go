package ui

import (
	"math/rand"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestPlaceMatchesLipgloss(t *testing.T) {
	styled := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1).Render("⚔️ Hero strikes!\n🛡 blocks\nok")
	contents := []string{
		"",
		"a",
		"short\na much longer line\nmid",
		"emoji 🏆 wide 🗺️\nx",
		styled,
		styled + "\n",
	}
	positions := []lipgloss.Position{lipgloss.Top, lipgloss.Center, lipgloss.Bottom, 0.3}

	for _, c := range contents {
		for _, w := range []int{0, 5, 20, 81} {
			for _, h := range []int{0, 2, 10} {
				for _, hp := range positions {
					for _, vp := range positions {
						want := lipgloss.Place(w, h, hp, vp, c)
						got := Place(w, h, hp, vp, c)
						if got != want {
							t.Fatalf("Place(%d,%d,%v,%v,%q)\n got: %q\nwant: %q", w, h, hp, vp, c, got, want)
						}
					}
				}
			}
		}
	}
}

func TestPlaceMatchesLipglossRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	pieces := []string{"a", "bc", " ", "⚔️", "🏆", "é", "中文", "\x1b[31mred\x1b[0m", "\n", "\t"}
	for n := 0; n < 2000; n++ {
		var content string
		for k := rng.Intn(12); k > 0; k-- {
			content += pieces[rng.Intn(len(pieces))]
		}
		w, h := rng.Intn(60), rng.Intn(20)
		hp, vp := lipgloss.Position(rng.Float64()), lipgloss.Position(rng.Float64())
		if got, want := Place(w, h, hp, vp, content), lipgloss.Place(w, h, hp, vp, content); got != want {
			t.Fatalf("Place(%d,%d,%v,%v,%q)\n got: %q\nwant: %q", w, h, hp, vp, content, got, want)
		}
	}
}
