package questing

import (
	"testing"
	"time"
)

func TestCharsPerTick_KeepsTicksAtLeastTypingFrameApart(t *testing.T) {
	cases := []struct {
		delay int
		want  int
	}{
		{delay: 0, want: 1},
		{delay: 1, want: 50},
		{delay: 10, want: 5},
		{delay: 20, want: 3},
		{delay: 50, want: 1},
		{delay: 100, want: 1},
	}
	for _, tc := range cases {
		m := Model{CharDelay: tc.delay}
		got := m.charsPerTick()
		if got != tc.want {
			t.Errorf("CharDelay %d: charsPerTick = %d, want %d", tc.delay, got, tc.want)
		}
		if tc.delay > 0 {
			interval := time.Duration(tc.delay*got) * time.Millisecond
			if interval < typingFrame {
				t.Errorf("CharDelay %d: tick interval %v shorter than %v", tc.delay, interval, typingFrame)
			}
		}
	}
}
