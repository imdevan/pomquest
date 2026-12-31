package domain

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// DefaultWorkSecs is the length of a quest (work) timer when none is given.
const DefaultWorkSecs = 25 * 60

// Default lengths of the options at the end of a chapter.
const (
	DefaultExploreSecs  = 10 * 60
	DefaultRestSecs     = 5 * 60
	DefaultLongRestSecs = 10 * 60
)

// Timers holds timer lengths in seconds, as given with --time. A zero length
// was not given, so the default applies.
type Timers struct {
	WorkSecs     int
	RestSecs     int
	LongRestSecs int
}

// Work returns the work timer length, or the default if none was given.
func (t Timers) Work() int {
	if t.WorkSecs > 0 {
		return t.WorkSecs
	}
	return DefaultWorkSecs
}

// Rest returns the rest timer length, or the default if none was given.
func (t Timers) Rest() int {
	if t.RestSecs > 0 {
		return t.RestSecs
	}
	return DefaultRestSecs
}

// LongRest returns the long rest timer length, or the default if none was given.
func (t Timers) LongRest() int {
	if t.LongRestSecs > 0 {
		return t.LongRestSecs
	}
	return DefaultLongRestSecs
}

// ParseTimers parses up to three comma-separated lengths, in the order work,
// rest, long rest. A plain number is minutes; one followed by "s" is seconds.
func ParseTimers(value string) (Timers, error) {
	var t Timers
	fields := []*int{&t.WorkSecs, &t.RestSecs, &t.LongRestSecs}
	parts := strings.Split(value, ",")
	if len(parts) > len(fields) {
		return Timers{}, fmt.Errorf("expected at most 3 times (work,rest,long rest), got %d", len(parts))
	}
	for i, part := range parts {
		part = strings.TrimSpace(part)
		digits, isSecs := strings.CutSuffix(part, "s")
		unit := 60
		if isSecs {
			unit = 1
		}
		n, err := strconv.Atoi(digits)
		if err != nil || n <= 0 || n > math.MaxInt32/unit {
			return Timers{}, fmt.Errorf("invalid time %q: use minutes (10) or seconds (5s)", part)
		}
		*fields[i] = n * unit
	}
	return t, nil
}
