package questing

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pomquest/internal/adapters/mouse"
	"github.com/pomquest/internal/app"
	"github.com/pomquest/internal/domain"
	"github.com/pomquest/internal/dungeon"
	"github.com/pomquest/internal/ui"
)

// ChapterChoice is an option on the end of chapter screen.
type ChapterChoice int

const (
	ChapterContinue ChapterChoice = iota
	ChapterRest
	ChapterDeepRest
)

const (
	// maxCompactCardWidth caps the cards where the log is too short for
	// portrait cards.
	maxCompactCardWidth = 26
	// minPortraitHeight and minPortraitWidth are the smallest portrait card
	// that fits every option title, one word per line.
	minPortraitHeight = 7
	minPortraitWidth  = 11
)

// ChapterOption is one card on the end of chapter screen.
type ChapterOption struct {
	Choice ChapterChoice
	Title  string
	Short  string // used when Title does not fit the card
	Secs   int
}

func chapterOptions(t domain.Timers) []ChapterOption {
	return []ChapterOption{
		{ChapterContinue, "continue exploring", "explore", domain.DefaultExploreSecs},
		{ChapterRest, "rest", "rest", t.Rest()},
		{ChapterDeepRest, "deep rest", "deep rest", t.LongRest()},
	}
}

// restOptions are the options once a rest is over.
func restOptions(t domain.Timers) []ChapterOption {
	return []ChapterOption{
		{ChapterContinue, "continue to next floor", "next floor", t.Work()},
		{ChapterRest, "continue resting", "keep resting", t.Rest()},
	}
}

// options returns the cards on the end of chapter screen.
func (m Model) options() []ChapterOption {
	if m.restOver {
		return restOptions(m.timers)
	}
	return chapterOptions(m.timers)
}

// formatLength formats a timer length, such as "10 min" or "5s".
func formatLength(secs int) string {
	switch {
	case secs%60 == 0:
		return fmt.Sprintf("%d min", secs/60)
	case secs < 60:
		return fmt.Sprintf("%ds", secs)
	default:
		return fmt.Sprintf("%dm%ds", secs/60, secs%60)
	}
}

// ChapterEnded reports whether the quest or rest timer has run out and the end of
// chapter screen is shown in place of the log.
func (m Model) ChapterEnded() bool { return m.DungeonState == "Completed" }

// endChapter completes the quest once its timer has run out. What the party
// was doing is kept, so that exploring on picks up from there.
func (m *Model) endChapter() tea.Cmd {
	if m.ChapterEnded() {
		return nil
	}
	if !dungeon.HasLivingHeroes(m.partyHeroes) {
		m.DungeonState = "Defeat"
		return m.appendActionLog("💀 THE PARTY HAS BEEN DEFEATED! All heroes have fallen.")
	}
	scrollCmd := m.exitScrollMode()
	m.resumeState = m.DungeonState
	m.DungeonState = "Completed"
	m.restOver = false
	m.showSummary = true
	m.chapterIdx = 0
	logCmd := m.appendActionLog(fmt.Sprintf("🏆 %s FOCUS TIMER EXPIRED! Quest completed successfully!", formatClock(m.ProgressData.TotalSecs)))
	return tea.Batch(scrollCmd, logCmd)
}

// updateChapter handles input on the end of chapter screen. It reports false
// for messages the quest screen should handle as usual, such as pause and quit.
func (m *Model) updateChapter(msg tea.Msg) (tea.Cmd, bool) {
	if m.showSummary {
		return nil, m.updateFloorSummary(msg)
	}
	n := len(m.options())
	switch msg := msg.(type) {
	case tea.MouseMsg:
		if mouse.ParseEvent(msg).Type == mouse.EventClick {
			for i := range n {
				if mouse.InBounds(chapterZoneID(i), msg) {
					m.chapterIdx = i
					return m.confirmChapterOption(), true
				}
			}
		}
		return nil, true

	case tea.KeyMsg:
		switch msg.String() {
		case "left", "h", "up", "k":
			m.chapterIdx = (m.chapterIdx + n - 1) % n
		case "right", "l", "down", "j":
			m.chapterIdx = (m.chapterIdx + 1) % n
		case "1", "2", "3":
			if i := int(msg.String()[0] - '1'); i < n {
				m.chapterIdx = i
			}
		case "enter", " ":
			return m.confirmChapterOption(), true
		default:
			return nil, false
		}
		return nil, true
	}
	return nil, false
}

// updateFloorSummary handles input on the floor summary, which comes before the
// options. It reports false for messages the quest screen should handle.
func (m *Model) updateFloorSummary(msg tea.Msg) bool {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		if mouse.ParseEvent(msg).Type == mouse.EventClick && mouse.InBounds(floorContinueZoneID, msg) {
			m.showSummary = false
		}
		return true

	case tea.KeyMsg:
		switch msg.String() {
		case "enter", " ":
			m.showSummary = false
			return true
		case "up", "down", "k", "j": // would scroll the hidden log
			return true
		}
	}
	return false
}

func (m *Model) confirmChapterOption() tea.Cmd {
	opt := m.options()[m.chapterIdx]
	if opt.Choice == ChapterContinue {
		return m.continueExploring(opt.Secs)
	}
	return m.startRest(opt.Secs)
}

// continueExploring starts a new timer and returns the party to the dungeon.
func (m *Model) continueExploring(secs int) tea.Cmd {
	m.DungeonState = m.resumeState
	m.restOver = false
	m.floor = app.FloorSpoils{}
	m.resetClock(secs)
	cmd := m.appendActionLog(fmt.Sprintf("🔦 The Party explores deeper into %s...", m.ProgressData.Destination))
	m.saveCurrentState()
	return tea.Batch(cmd, m.tmuxCmd())
}

// chapterHint is the footer line of the end of chapter screen. It names the
// selected option, so the screen is usable where a short terminal cuts off
// the cards.
func (m Model) chapterHint() string {
	style := lipgloss.NewStyle().Foreground(m.Theme.Muted).MarginTop(1)
	if m.showSummary {
		return style.Render("enter: continue • ?: help")
	}
	opt := m.options()[m.chapterIdx]
	return style.Render(fmt.Sprintf("←/→: choose • enter: %s (%s) • ?: help", opt.Short, formatLength(opt.Secs)))
}

// chapterHeading is the title above the options.
func (m Model) chapterHeading() string {
	if m.restOver {
		return "🏕️ End of rest"
	}
	return "Choose One"
}

func chapterZoneID(i int) string { return fmt.Sprintf("chapter_card_%d", i) }

// ChapterComponent renders the end of chapter options in the space of the log.
type ChapterComponent struct {
	theme   ui.Theme
	heading string
	options []ChapterOption
	active  int
	width   int
	height  int
}

func NewChapterComponent(theme ui.Theme, heading string, options []ChapterOption, active, width, height int) ChapterComponent {
	return ChapterComponent{theme: theme, heading: heading, options: options, active: active, width: width, height: height}
}

// cardSize returns the size of a card without its shadow, and the rows left
// for the heading. Cards are portrait, 3:4 like the dungeon select cards (a
// terminal cell is about twice as tall as wide), when the height allows it.
func (c ChapterComponent) cardSize(maxWidth int) (width, height, headingRows int) {
	avail := c.height - 1 // the active card's shadow takes a row
	headingRows = min(2, max(0, avail-minPortraitHeight))
	height = avail - headingRows
	if height < minPortraitHeight {
		const compactHeight = 4
		return min(maxCompactCardWidth, maxWidth), compactHeight, min(2, max(0, avail-compactHeight))
	}
	width = max(minPortraitWidth, height*3/2)
	if width > maxWidth {
		width = maxWidth
		height = max(minPortraitHeight, width*2/3)
	}
	return width, height, headingRows
}

func (c ChapterComponent) View() string {
	const gap = 1
	n := len(c.options)
	// Each card is drawn with a 2 column offset for the active card's shadow.
	cardWidth, cardHeight, headingRows := c.cardSize((c.width-gap*(n-1))/n - 2)
	innerWidth := max(1, cardWidth-2)
	portrait := cardHeight >= minPortraitHeight

	cardStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(c.theme.Border).Width(innerWidth).Height(cardHeight-2).
		Align(lipgloss.Center, lipgloss.Center)
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(c.theme.Primary).Align(lipgloss.Center)
	timeStyle := lipgloss.NewStyle().Foreground(c.theme.Secondary)

	var cards []string
	for i, opt := range c.options {
		title, sep := opt.Title, "\n"
		if portrait {
			title, sep = strings.Join(ui.WrapText(title, innerWidth), "\n"), "\n\n"
		} else if lipgloss.Width(title) > innerWidth {
			title = opt.Short
		}
		body := titleStyle.Render(title) + sep + timeStyle.Render(formatLength(opt.Secs))
		var card string
		if i == c.active {
			card = ui.CompositeActiveOffsetCard2x1(cardStyle.BorderForeground(c.theme.Primary).Render(body), c.theme.Border)
		} else {
			card = ui.PadCardLeft2x1(cardStyle.Render(body))
		}
		if i > 0 {
			cards = append(cards, strings.Repeat(" ", gap))
		}
		cards = append(cards, mouse.Mark(chapterZoneID(i), strings.TrimRight(card, "\n")))
	}
	content := lipgloss.JoinHorizontal(lipgloss.Top, cards...)

	if headingRows > 0 {
		heading := lipgloss.NewStyle().Bold(true).Foreground(c.theme.Headings).
			Render(c.heading) + strings.Repeat("\n", headingRows-1)
		content = lipgloss.JoinVertical(lipgloss.Center, heading, content)
	}
	return lipgloss.Place(c.width, c.height, lipgloss.Center, lipgloss.Center, content)
}
