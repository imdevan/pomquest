package questing

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pomquest/internal/app"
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
	log := "🏕️ The Party makes camp and settles in to rest..."
	if m.restOver {
		log = "🏕️ The Party stays at camp and rests a while longer..."
	}
	m.DungeonState = stateResting
	m.restOver = false
	m.rest = app.RestTally{}
	m.resetClock(secs)
	cmd := m.appendActionLog(log)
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

	before := m.heroHealth()
	var cmds []tea.Cmd
	for _, log := range dungeon.RestEncounter(m.partyHeroes, m.rng) {
		cmds = append(cmds, m.appendActionLog(log))
	}
	m.recordHealed(before)
	m.TurnTickSecs = 0
	m.trimLog()
	m.refreshHeroCards()
	return tea.Batch(cmds...)
}

// endRest readies the party's abilities and shows the rest summary, then asks
// whether to move on to the next floor or keep resting (restOptions).
func (m *Model) endRest() tea.Cmd {
	scrollCmd := m.exitScrollMode()
	dungeon.ResetAbilities(m.partyHeroes)
	m.DungeonState = "Completed"
	m.restOver = true
	m.showSummary = true
	m.chapterIdx = 0
	logCmd := m.appendActionLog(fmt.Sprintf("☀️ %s of rest is over. The Party's abilities are ready again!", formatLength(m.ProgressData.TotalSecs)))
	m.trimLog()
	return tea.Batch(scrollCmd, logCmd)
}
