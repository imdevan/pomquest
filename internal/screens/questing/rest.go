package questing

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pomquest/internal/dungeon"
)

// stateResting is the DungeonState while the party rests. The scene plays in
// the log, and the quest clock counts the rest.
const stateResting = "Resting"

// maxRestEncounterSecs is the time between rest encounters. Rests too short to
// fit several get them more often.
const maxRestEncounterSecs = 30

func restEncounterSecs(totalSecs int) int {
	return min(maxRestEncounterSecs, max(1, totalSecs/5))
}

// Resting reports whether the party is resting.
func (m Model) Resting() bool { return m.DungeonState == stateResting }

// startRest makes camp for secs. resumeState is kept, so that exploring on
// afterwards picks up from where the chapter ended.
func (m *Model) startRest(secs int) tea.Cmd {
	m.DungeonState = stateResting
	m.restOver = false
	m.resetClock(secs)
	cmd := m.appendActionLog("🏕️ The Party makes camp and settles in to rest...")
	m.saveCurrentState()
	return tea.Batch(cmd, m.tmuxCmd())
}

// tickRest runs every second of a rest.
func (m *Model) tickRest() tea.Cmd {
	if m.ProgressData.CurrentSecs >= m.ProgressData.TotalSecs {
		return m.endRest()
	}
	m.updatePacingDots()
	if m.TurnTickSecs >= 3 {
		m.TurnTickSecs = 0
	}
	if m.ProgressData.CurrentSecs%restEncounterSecs(m.ProgressData.TotalSecs) != 0 {
		return nil
	}

	var cmds []tea.Cmd
	for _, log := range dungeon.RestEncounter(m.partyHeroes, m.rng) {
		cmds = append(cmds, m.appendActionLog(log))
	}
	m.TurnTickSecs = 0
	m.trimLog()
	m.refreshHeroCards()
	return tea.Batch(cmds...)
}

// endRest readies the party's abilities and asks what to do next.
//
// TODO(feature 9): the end of rest scene has its own two options. Until then
// this goes back to the end of chapter options.
func (m *Model) endRest() tea.Cmd {
	scrollCmd := m.exitScrollMode()
	dungeon.ResetAbilities(m.partyHeroes)
	m.DungeonState = "Completed"
	m.restOver = true
	m.showSummary = false
	m.chapterIdx = 0
	logCmd := m.appendActionLog(fmt.Sprintf("☀️ %s of rest is over. The Party's abilities are ready again!", formatLength(m.ProgressData.TotalSecs)))
	m.trimLog()
	return tea.Batch(scrollCmd, logCmd)
}
