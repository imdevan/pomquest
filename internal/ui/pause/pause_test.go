package pause

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pomquest/internal/ui"
)

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func open() Model {
	m := New(ui.Theme{})
	m.Open()
	return m
}

func TestUpdate_HiddenPassesThrough(t *testing.T) {
	m := New(ui.Theme{})
	for _, msg := range []tea.Msg{runes("p"), tea.KeyMsg{Type: tea.KeyEsc}, tea.MouseMsg{}} {
		if _, _, handled := m.Update(msg); handled {
			t.Errorf("expected %v to pass through while hidden", msg)
		}
	}
}

func TestUpdate_ResumeKeysClose(t *testing.T) {
	for _, msg := range []tea.KeyMsg{runes("p"), {Type: tea.KeyEsc}} {
		m, action, handled := open().Update(msg)
		if !handled || action != ActionResume || m.Visible {
			t.Errorf("%q: handled=%v action=%v visible=%v", msg.String(), handled, action, m.Visible)
		}
	}
}

func TestUpdate_NavigateAndSelect(t *testing.T) {
	m := open()
	m, _, _ = m.Update(runes("j"))
	m, _, _ = m.Update(runes("j"))
	if m.Cursor != 2 {
		t.Fatalf("expected cursor 2, got %d", m.Cursor)
	}
	m, _, _ = m.Update(runes("j"))
	if m.Cursor != 0 {
		t.Fatalf("expected cursor to wrap to 0, got %d", m.Cursor)
	}
	m, _, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m, action, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if action != ActionQuit || m.Visible {
		t.Fatalf("expected quit selected and menu closed, got action=%v visible=%v", action, m.Visible)
	}
}

func TestUpdate_RestartAsksFirst(t *testing.T) {
	m, action, handled := open().Update(runes("r"))
	if !handled || action != ActionNone || !m.Visible || !m.Confirming() {
		t.Fatalf("expected r to ask first: handled=%v action=%v visible=%v confirming=%v", handled, action, m.Visible, m.Confirming())
	}
	if out := m.Popup(); !strings.Contains(out, "Restart the quest?") {
		t.Errorf("expected confirm prompt in popup")
	}
	m, action, _ = m.Update(runes("y"))
	if action != ActionRestart || m.Visible {
		t.Fatalf("expected y to restart, action=%v visible=%v", action, m.Visible)
	}
}

func TestUpdate_RestartCancel(t *testing.T) {
	for _, cancel := range []tea.KeyMsg{runes("n"), {Type: tea.KeyEsc}, {Type: tea.KeyEnter}} {
		m, _, _ := open().Update(runes("r"))
		m, action, _ := m.Update(cancel)
		if action != ActionNone || !m.Visible || m.Confirming() {
			t.Errorf("%q: expected cancel back to menu, action=%v visible=%v confirming=%v", cancel.String(), action, m.Visible, m.Confirming())
		}
	}
}

func TestUpdate_RestartEnterOnYes(t *testing.T) {
	m := open()
	m.Cursor = 1
	m, _, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.Confirming() {
		t.Fatalf("expected enter on Restart to ask first")
	}
	m, _, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m, action, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if action != ActionRestart {
		t.Fatalf("expected enter on Yes to restart, got %v", action)
	}
}

func TestUpdate_SwallowsOtherInput(t *testing.T) {
	m := open()
	for _, msg := range []tea.Msg{runes("x"), tea.MouseMsg{}} {
		var action Action
		var handled bool
		m, action, handled = m.Update(msg)
		if !handled || action != ActionNone || !m.Visible {
			t.Errorf("%v: handled=%v action=%v visible=%v", msg, handled, action, m.Visible)
		}
	}
	if _, _, handled := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC}); handled {
		t.Errorf("expected ctrl+c to pass through")
	}
}

func TestView(t *testing.T) {
	base := strings.Repeat(strings.Repeat(".", 60)+"\n", 20)
	m := New(ui.Theme{})
	if got := m.View(base, 60, 20); got != base {
		t.Errorf("expected hidden menu to leave base unchanged")
	}
	m.Open()
	out := m.WithSubtitle("01:00 / 25:00").View(base, 60, 20)
	for _, want := range []string{"Paused", "01:00 / 25:00", "Resume", "Restart", "Save & quit"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected view to contain %q", want)
		}
	}
}
