package ui

import (
	"fmt"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestLineWidth_MatchesStringWidth(t *testing.T) {
	lines := []string{"", "plain", "\x1b[31mred\x1b[0m", "🏰 castle", "󱢾 2 󰒘 4", "宽字符"}
	for _, l := range lines {
		for range 2 { // second pass hits the cache
			if got, want := lineWidth(l), ansi.StringWidth(l); got != want {
				t.Errorf("lineWidth(%q) = %d, want %d", l, got, want)
			}
		}
	}
}

func TestLineWidth_CacheStaysBounded(t *testing.T) {
	for i := range lineWidthCacheLimit * 2 {
		l := fmt.Sprintf("line %d", i)
		if got, want := lineWidth(l), ansi.StringWidth(l); got != want {
			t.Fatalf("lineWidth(%q) = %d, want %d", l, got, want)
		}
	}
	lineWidthMu.Lock()
	n := len(lineWidthCache)
	lineWidthMu.Unlock()
	if n > lineWidthCacheLimit {
		t.Fatalf("cache holds %d lines, limit %d", n, lineWidthCacheLimit)
	}
}
