package tmux

import "testing"

func TestWindowFocusedIn(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want bool
	}{
		{"focused client on window", "attached,focused,UTF-8|@3", true},
		{"focused client elsewhere", "attached,focused,UTF-8|@4", false},
		{"unfocused client on window", "attached,UTF-8|@3", false},
		{"one of several clients", "attached,UTF-8|@3\nattached,focused,UTF-8|@3", true},
		{"no clients", "", false},
	}
	for _, c := range cases {
		if got := windowFocusedIn(c.out, "@3"); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
