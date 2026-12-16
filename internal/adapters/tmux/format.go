package tmux

import "fmt"

// Nerd Font moon phases (nf-weather-moon_alt_*) used as a progress spinner.
var standardMoonPhases = []rune{
	'', // new
	'', // waxing crescent 1
	'', // waxing crescent 2
	'', // waxing crescent 3
	'', // waxing crescent 4
	'', // waxing crescent 5
	'', // waxing crescent 6
	'', // first quarter
	'', // waxing gibbous 1
	'', // waxing gibbous 2
	'', // waxing gibbous 3
	'', // waxing gibbous 4
	'', // waxing gibbous 5
	'', // waxing gibbous 6
	'', // full
}

var invertedMoonPhases = []rune{
	'', // full
	'', // waning gibbous 1
	'', // waning gibbous 2
	'', // waning gibbous 3
	'', // waning gibbous 4
	'', // waning gibbous 5
	'', // waning gibbous 6
	'', // third quarter
	'', // waning crescent 1
	'', // waning crescent 2
	'', // waning crescent 3
	'', // waning crescent 4
	'', // waning crescent 5
	'', // waning crescent 6
	'', // new
}

// phaseThresholds are the percent-remaining cut-offs for each moon phase,
// matching timr. Anything below the last threshold is the final phase.
var phaseThresholds = []float64{96.5, 89.5, 82.5, 75.5, 68.5, 61.5, 54.5, 47.5, 40.5, 33.5, 26.5, 19.5, 12.5, 5.5}

const (
	// ClockIcon is shown when the moon-phase progress spinner is disabled.
	ClockIcon = "⏰"
	// DoneName is the window name once the quest clock completes.
	DoneName = "⏰ done!"
)

// MoonPhase returns the moon-phase glyph for the given elapsed/total seconds.
// The moon waxes from new to full as the quest progresses, or wanes from
// full to new when inverted.
func MoonPhase(elapsedSecs, totalSecs int, inverted bool) string {
	phases := standardMoonPhases
	if inverted {
		phases = invertedMoonPhases
	}
	if totalSecs <= 0 {
		return string(phases[0])
	}
	pctRemaining := float64(totalSecs-elapsedSecs) / float64(totalSecs) * 100.0
	idx := len(phaseThresholds)
	for i, t := range phaseThresholds {
		if pctRemaining >= t {
			idx = i
			break
		}
	}
	return string(phases[idx])
}

// FormatQuestClock returns the tmux window name for the quest clock: a moon
// phase spinner followed by the time remaining, e.g. " 24:59".
func FormatQuestClock(elapsedSecs, totalSecs int, showProgress, inverted bool) string {
	remaining := totalSecs - elapsedSecs
	if remaining < 0 {
		remaining = 0
	}
	if totalSecs > 0 && remaining == 0 {
		return DoneName
	}

	h := remaining / 3600
	m := (remaining / 60) % 60
	s := remaining % 60

	var remStr string
	if h > 0 {
		remStr = fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	} else {
		remStr = fmt.Sprintf("%02d:%02d", m, s)
	}

	prefix := ClockIcon
	if showProgress {
		prefix = MoonPhase(elapsedSecs, totalSecs, inverted)
	}
	return prefix + " " + remStr
}
