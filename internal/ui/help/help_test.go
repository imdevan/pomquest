package help

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pomquest/internal/ui"
)

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func newModel() Model {
	return New(ui.Theme{}, "Test", Bind("enter", "select"), Bind("q", "quit"))
}

func TestUpdate_QuestionMarkToggles(t *testing.T) {
	m := newModel()
	m, handled := m.Update(runes("?"))
	if !handled || !m.Visible {
		t.Fatalf("expected ? to open help, handled=%v visible=%v", handled, m.Visible)
	}
	m, handled = m.Update(runes("?"))
	if !handled || m.Visible {
		t.Fatalf("expected ? to close help, handled=%v visible=%v", handled, m.Visible)
	}
}

func TestUpdate_HiddenPassesKeysThrough(t *testing.T) {
	m := newModel()
	for _, msg := range []tea.Msg{runes("q"), tea.KeyMsg{Type: tea.KeyEsc}, tea.KeyMsg{Type: tea.KeyEnter}, tea.MouseMsg{}} {
		if _, handled := m.Update(msg); handled {
			t.Errorf("expected %v to pass through while hidden", msg)
		}
	}
}

func TestUpdate_VisibleSwallowsAndCloses(t *testing.T) {
	for _, closeMsg := range []tea.KeyMsg{runes("q"), {Type: tea.KeyEsc}} {
		m := newModel()
		m.Visible = true

		m, handled := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		if !handled || !m.Visible {
			t.Fatalf("expected enter swallowed while open")
		}
		if _, handled := m.Update(tea.MouseMsg{}); !handled {
			t.Fatalf("expected mouse swallowed while open")
		}
		m, handled = m.Update(closeMsg)
		if !handled || m.Visible {
			t.Fatalf("expected %q to close help", closeMsg.String())
		}
	}
}

func TestUpdate_CtrlCPassesThrough(t *testing.T) {
	m := newModel()
	m.Visible = true
	m, handled := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if handled || m.Visible {
		t.Fatalf("expected ctrl+c to close help and pass through, handled=%v visible=%v", handled, m.Visible)
	}
}

func TestHint(t *testing.T) {
	if got := newModel().Hint(); !strings.Contains(got, "?: help") {
		t.Fatalf("expected hint to contain '?: help', got %q", got)
	}
}

func TestPopup_ListsAllKeys(t *testing.T) {
	p := newModel().Popup()
	for _, want := range []string{"Test", "enter", "select", "quit", "close help", "╭", "╯"} {
		if !strings.Contains(p, want) {
			t.Errorf("expected %q in popup:\n%s", want, p)
		}
	}
}

func TestView_HiddenReturnsBase(t *testing.T) {
	base := "hello\nworld"
	if got := newModel().View(base, 40, 10); got != base {
		t.Fatalf("expected base unchanged, got %q", got)
	}
}

func TestOverlay_Centers(t *testing.T) {
	bg := strings.TrimSuffix(strings.Repeat(strings.Repeat(".", 20)+"\n", 9), "\n")
	fg := "AB\nCD"
	out := Overlay(bg, fg, 20, 9)
	lines := strings.Split(out, "\n")
	if len(lines) != 9 {
		t.Fatalf("expected 9 lines, got %d", len(lines))
	}
	// top = (9-2)/2 = 3, left = (20-2)/2 = 9
	for i, want := range map[int]string{3: "AB", 4: "CD"} {
		plain := stripANSI(lines[i])
		if plain != strings.Repeat(".", 9)+want+strings.Repeat(".", 9) {
			t.Errorf("line %d = %q", i, plain)
		}
		if w := lipgloss.Width(lines[i]); w != 20 {
			t.Errorf("line %d width = %d, want 20", i, w)
		}
	}
	if stripANSI(lines[0]) != strings.Repeat(".", 20) {
		t.Errorf("expected untouched background line, got %q", lines[0])
	}
}

func TestOverlay_PadsShortBackground(t *testing.T) {
	out := Overlay("x", "POP", 9, 5)
	lines := strings.Split(out, "\n")
	if len(lines) != 5 {
		t.Fatalf("expected background padded to 5 lines, got %d", len(lines))
	}
	if got := stripANSI(lines[2]); got != "   POP" {
		t.Errorf("expected popup centered on padded line, got %q", got)
	}
}

func stripANSI(s string) string {
	return strings.ReplaceAll(s, "\x1b[0m", "")
}
