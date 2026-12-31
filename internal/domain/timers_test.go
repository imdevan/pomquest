package domain

import "testing"

func TestParseTimers(t *testing.T) {
	valid := map[string]Timers{
		"5s,3s,10":    {WorkSecs: 5, RestSecs: 3, LongRestSecs: 600},
		"5s":          {WorkSecs: 5},
		"25,5":        {WorkSecs: 1500, RestSecs: 300},
		" 90s , 2, 3": {WorkSecs: 90, RestSecs: 120, LongRestSecs: 180},
	}
	for in, want := range valid {
		if got, err := ParseTimers(in); err != nil || got != want {
			t.Errorf("ParseTimers(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "s", "0", "-5s", "5m", "1.5", "5s,,10", "1,2,3,4", "99999999999"} {
		if got, err := ParseTimers(in); err == nil {
			t.Errorf("ParseTimers(%q) = %+v, want an error", in, got)
		}
	}
}

func TestTimersWorkDefault(t *testing.T) {
	if got := (Timers{}).Work(); got != DefaultWorkSecs {
		t.Errorf("Work() = %d, want %d", got, DefaultWorkSecs)
	}
}
