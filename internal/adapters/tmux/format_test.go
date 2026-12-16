package tmux

import "testing"

func TestMoonPhaseBounds(t *testing.T) {
	tests := []struct {
		name           string
		elapsed, total int
		inverted       bool
		want           rune
	}{
		{"start", 0, 1500, false, standardMoonPhases[0]},
		{"end", 1500, 1500, false, standardMoonPhases[14]},
		{"half", 750, 1500, false, standardMoonPhases[7]},
		{"inverted start", 0, 1500, true, invertedMoonPhases[0]},
		{"overflow", 9999, 1500, false, standardMoonPhases[14]},
		{"zero total", 10, 0, false, standardMoonPhases[0]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MoonPhase(tt.elapsed, tt.total, tt.inverted); got != string(tt.want) {
				t.Errorf("got %q, want %q", got, string(tt.want))
			}
		})
	}
}

func TestFormatQuestClock(t *testing.T) {
	newMoon := string(standardMoonPhases[0])
	tests := []struct {
		name               string
		elapsed, total     int
		progress, inverted bool
		want               string
	}{
		{"start", 0, 1500, true, false, newMoon + " 25:00"},
		{"no progress", 60, 1500, false, false, ClockIcon + " 24:00"},
		{"hours", 0, 3661, false, false, ClockIcon + " 01:01:01"},
		{"done", 1500, 1500, true, false, DoneName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatQuestClock(tt.elapsed, tt.total, tt.progress, tt.inverted); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
