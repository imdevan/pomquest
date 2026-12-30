package questing

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pomquest/internal/adapters/alarm"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
)

// rung records the settings of alarms started during tests, which stay silent.
var rung []string

func TestMain(m *testing.M) {
	startAlarm = func(setting string) *alarm.Player {
		rung = append(rung, setting)
		p := alarm.Start("")
		p.Stop()
		return p
	}
	os.Exit(m.Run())
}

// finishQuest returns a model just after the tick that ends the quest.
func finishQuest(t *testing.T, enabled bool) Model {
	t.Helper()
	rung = nil
	cfg := domain.DefaultConfig()
	cfg.Alarm = enabled
	cfg.QuestAlarm = "/quest.mp3"
	cfg.RestAlarm = "/rest.mp3"
	cfg.UpdateTmuxWindow = false
	cfg.CharDelay = 0
	dbPath := filepath.Join(t.TempDir(), "alarm.db")
	t.Cleanup(func() { _ = app.CloseDB(dbPath) })
	m := NewModelWithDBPath(cfg, dbPath)
	m.SetDimensions(100, 40)

	m.ProgressData.CurrentSecs = m.ProgressData.TotalSecs - 2
	m = update(m, tickMsg{})
	if len(rung) != 0 {
		t.Fatal("alarm rang before the quest ended")
	}
	m.isTyping = false
	return update(m, tickMsg{})
}

func update(m Model, msg tea.Msg) Model {
	updated, _ := m.Update(msg)
	return updated.(Model)
}

func TestQuestEndRingsQuestAlarmOnce(t *testing.T) {
	m := finishQuest(t, true)
	if !m.AlarmRinging() || !strings.Contains(m.View(), "press any key to silence") {
		t.Fatal("expected the alarm and its hint")
	}
	m = update(m, tickMsg{})
	if len(rung) != 1 || rung[0] != "/quest.mp3" {
		t.Fatalf("expected the quest alarm once, got %v", rung)
	}
	if m = update(m, alarmDoneMsg{player: m.alarm}); m.AlarmRinging() {
		t.Fatal("expected a finished alarm to clear")
	}
}

func TestAlarmOff(t *testing.T) {
	if m := finishQuest(t, false); m.AlarmRinging() || len(rung) != 0 {
		t.Fatal("expected no alarm when alarm = false")
	}
}

func TestAnyKeySilencesAlarm(t *testing.T) {
	m := update(finishQuest(t, true), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	if m.AlarmRinging() || m.Help.Visible {
		t.Fatal("expected the key to silence the alarm and do nothing else")
	}
}

func TestQuitSilencesAlarm(t *testing.T) {
	m := update(finishQuest(t, true), tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if m.AlarmRinging() || !m.Quitted {
		t.Fatal("expected q to silence and quit")
	}
}
