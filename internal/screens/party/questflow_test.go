package party

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pomquest/internal/domain"
)

func questFlowModel() Model {
	m := NewModel(domain.DefaultConfig())
	m.QuestFlow = true
	m.Width, m.Height = 160, 50
	m.Responsive.SetWidth(160)
	return m
}

func TestQuestFlow_EnterOnLivingHeroCompletes(t *testing.T) {
	m := questFlowModel()
	m.ActiveIndex = 0 // jimmothy, alive

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := updated.(Model)
	if !got.Completed {
		t.Fatalf("expected Completed after enter on living hero in quest flow")
	}
	if got.NavToReroll {
		t.Fatalf("expected no reroll navigation")
	}
}

func TestQuestFlow_RRerollsLivingHero(t *testing.T) {
	m := questFlowModel()
	m.ActiveIndex = 1 // applebee, alive

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	got := updated.(Model)
	if !got.NavToReroll || got.RerollTargetIndex != 1 {
		t.Fatalf("expected reroll of hero 1, got NavToReroll=%v target=%d", got.NavToReroll, got.RerollTargetIndex)
	}
	if got.Completed {
		t.Fatalf("r must not complete the party step")
	}
}

func TestQuestFlow_EnterOnDeadHeroRecruits(t *testing.T) {
	m := questFlowModel()
	m.ActiveIndex = 3 // sam, dead

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := updated.(Model)
	if !got.NavToReroll || got.Completed {
		t.Fatalf("expected enter on dead hero to recruit, got NavToReroll=%v Completed=%v", got.NavToReroll, got.Completed)
	}
}

func TestNonQuestFlow_RIgnoresLivingHero(t *testing.T) {
	m := NewModel(domain.DefaultConfig())
	m.ActiveIndex = 0

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	got := updated.(Model)
	if got.NavToReroll || got.Completed {
		t.Fatalf("outside quest flow, r on a living hero should do nothing")
	}
}

func TestQuestFlow_ViewShowsAssembleTitleAndHelp(t *testing.T) {
	view := questFlowModel().View()
	if !strings.Contains(view, "ASSEMBLE YOUR PARTY") {
		t.Errorf("expected quest flow title, got:\n%s", view)
	}
	for _, want := range []string{"select", "reroll", "continue", "back"} {
		if !strings.Contains(view, want) {
			t.Errorf("expected %q in help, got:\n%s", want, view)
		}
	}
	for _, unwanted := range []string{"jump hero", "1-4"} {
		if strings.Contains(view, unwanted) {
			t.Errorf("expected %q removed from help, got:\n%s", unwanted, view)
		}
	}
}
