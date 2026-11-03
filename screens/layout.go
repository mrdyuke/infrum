package screens

import (
	"charm.land/lipgloss/v2"

	"github.com/mrdyuke/infrum/screens/logo"
	"github.com/mrdyuke/infrum/screens/styles"
)

// totalSteps is the number of questions in the wizard, shown in the header.
const totalSteps = 4

// layout describes one wizard step: its position, heading, body blocks and key
// hints. Screens build a layout and hand it to view(); no screen places content
// by hand, so every step shares the same frame, spacing and centering.
type layout struct {
	term    *Terminal
	step    int
	section string
	title   string
	body    []string
	hints   []styles.Hint
}

func (l layout) view() string {
	textWidth := styles.TextWidth(l.term.Width)

	blocks := make([]string, 0, 8)
	if styles.ShowLogo(l.term.Width, l.term.Height) {
		blocks = append(blocks, styles.Logo(logo.Logo), styles.Subtitle("Go project scaffolding"), "")
	}
	blocks = append(blocks,
		styles.Header(textWidth, l.step, totalSteps, l.section),
		styles.Rule(textWidth),
		"",
		styles.Title(textWidth, l.title),
		"",
	)
	blocks = append(blocks, l.body...)
	blocks = append(blocks, "", styles.Hints(l.hints...))

	panel := styles.Frame(styles.FrameWidth(l.term.Width), lipgloss.JoinVertical(lipgloss.Left, blocks...))
	return styles.Center(l.term.Width, l.term.Height, panel)
}

// truncate shortens text to width columns, keeping the end of the string.
func truncate(text string, width int) string {
	if width <= 1 || lipgloss.Width(text) <= width {
		return text
	}

	runes := []rune(text)
	for len(runes) > 0 && lipgloss.Width("…"+string(runes)) > width {
		runes = runes[1:]
	}
	return "…" + string(runes)
}
