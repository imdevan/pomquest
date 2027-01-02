package questing

import "testing"

func TestTypedPrefix_KeepsEmojiWhole(t *testing.T) {
	const hand = "🖐\ufe0f"
	msg := "a " + hand + " Hand"
	for n, want := range []string{"", "a", "a ", "a " + hand, "a " + hand, "a " + hand + " "} {
		if got := typedPrefix(msg, n); got != want {
			t.Errorf("typedPrefix(%d) = %q, want %q", n, got, want)
		}
	}
	if got := typedPrefix(msg, 100); got != msg {
		t.Errorf("past the end = %q, want %q", got, msg)
	}
}

func TestDisplayLogMessages_NeverSplitsEmojiWhileTyping(t *testing.T) {
	const hand = "🖐\ufe0f"
	m := Model{LogMessages: []string{hand}, activeAction: hand, activeCharIdx: 1, isTyping: true}
	if got := m.displayLogMessages()[0]; got != hand {
		t.Errorf("displayed %q, want %q", got, hand)
	}
}
