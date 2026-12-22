package ui

import (
	"sync"

	"github.com/charmbracelet/x/ansi"
)

// lineWidthCacheLimit bounds the line width cache. A frame is a few dozen
// lines, so this holds many frames; it is cleared when full.
const lineWidthCacheLimit = 4096

var (
	lineWidthMu    sync.Mutex
	lineWidthCache = make(map[string]int, 256)
)

// lineWidth returns ansi.StringWidth(l), remembering results. Width
// measurement is grapheme-aware and dominates render time, while most lines
// of a frame (borders, cached cards, padding) repeat from the frame before;
// hashing a line is far cheaper than measuring it.
func lineWidth(l string) int {
	lineWidthMu.Lock()
	w, ok := lineWidthCache[l]
	lineWidthMu.Unlock()
	if ok {
		return w
	}
	w = ansi.StringWidth(l)
	lineWidthMu.Lock()
	if len(lineWidthCache) >= lineWidthCacheLimit {
		clear(lineWidthCache)
	}
	lineWidthCache[l] = w
	lineWidthMu.Unlock()
	return w
}
