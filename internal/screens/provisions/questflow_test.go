package provisions

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pomquest/internal/domain"
)

func questFlowStore(t *testing.T) Model {
	t.Helper()
	m := NewModelWithDBPath(domain.DefaultConfig(), filepath.Join(t.TempDir(), "store.db"))
	m.QuestFlow = true
	m.Cursor = len(m.Catalog) // purchase row
	return m
}

func TestQuestFlow_EmptyCartSetsOut(t *testing.T) {
	m := questFlowStore(t)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !updated.(Model).Completed {
		t.Fatalf("expected empty cart to set out in quest flow")
	}
}

func TestQuestFlow_SuccessfulPurchaseSetsOut(t *testing.T) {
	m := questFlowStore(t)
	m.Cart[0] = 1 // 1 lb food, affordable
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := updated.(Model)
	if !got.Completed {
		t.Fatalf("expected successful purchase to set out, notice: %q", got.StatusNotice)
	}
	if got.Party.FoodLbs < 1 {
		t.Fatalf("expected purchased food applied, got %d", got.Party.FoodLbs)
	}
}

func TestQuestFlow_InsufficientCoinsStays(t *testing.T) {
	m := questFlowStore(t)
	m.Cart[0] = 1_000_000
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := updated.(Model)
	if got.Completed {
		t.Fatalf("expected failed purchase to keep player in store")
	}
	if !strings.Contains(got.StatusNotice, "Insufficient coins") {
		t.Fatalf("expected insufficient coins notice, got %q", got.StatusNotice)
	}
}

func TestNonQuestFlow_EmptyCartDoesNotComplete(t *testing.T) {
	m := questFlowStore(t)
	m.QuestFlow = false
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if updated.(Model).Completed {
		t.Fatalf("outside quest flow the store never completes")
	}
}

func TestQuestFlow_ViewShowsSetOutLabel(t *testing.T) {
	m := questFlowStore(t)
	m.Width, m.Height = 160, 60
	m.Responsive.SetWidth(160)
	if view := m.View(); !strings.Contains(view, "Purchase & Set Out") {
		t.Errorf("expected 'Purchase & Set Out' row, got:\n%s", view)
	}
}
