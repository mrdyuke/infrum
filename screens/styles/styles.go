// Package styles is the visual design system of the infrum wizard.
//
// It owns the palette, the measurements and the small set of render helpers
// that screens compose. A visual change should be a change to this file, not
// to every screen.
package styles

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// Palette. One accent on top of a muted greyscale, readable on dark terminals.
var (
	Accent = lipgloss.Color("#7C6CF6")
	Text   = lipgloss.Color("#E6E6F0")
	Muted  = lipgloss.Color("#8C8CA1")
	Line   = lipgloss.Color("#3B3B52")
	Danger = lipgloss.Color("#F06A6A")
	Good   = lipgloss.Color("#5FD0A0")
)

// Layout measurements.
const (
	// DefaultWidth and DefaultHeight are used until the terminal reports its
	// real size through tea.WindowSizeMsg.
	DefaultWidth  = 80
	DefaultHeight = 24

	// LogoWidth is the printed width of screens/logo/logo.tmpl.
	LogoWidth = 48

	minFrameWidth    = 34
	maxFrameWidth    = 76
	frameChrome      = 6 // two border columns plus four padding columns
	minWidthForNotes = 46
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(Text)
	subtleStyle = lipgloss.NewStyle().Foreground(Muted)
	keyStyle    = lipgloss.NewStyle().Bold(true).Foreground(Muted)
	accentStyle = lipgloss.NewStyle().Bold(true).Foreground(Accent)
	labelStyle  = lipgloss.NewStyle().Foreground(Text)
	dangerStyle = lipgloss.NewStyle().Foreground(Danger)
	goodStyle   = lipgloss.NewStyle().Foreground(Good)
	frameStyle  = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Line).
			Padding(1, 2)
	inputStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(Accent)
)

// FrameWidth is the outer width of the framed layout for a terminal of
// termWidth columns. It shrinks with the terminal and stops growing at a
// comfortable reading width.
func FrameWidth(termWidth int) int {
	if termWidth <= 0 {
		termWidth = DefaultWidth
	}
	return clamp(termWidth-4, minFrameWidth, maxFrameWidth)
}

// InnerWidth is the usable text width inside the frame, with border and
// padding removed.
func InnerWidth(termWidth int) int {
	return FrameWidth(termWidth) - frameChrome
}

// ShowLogo reports whether the ASCII banner fits the current terminal.
func ShowLogo(termWidth, termHeight int) bool {
	if termHeight > 0 && termHeight < DefaultHeight {
		return false
	}
	return InnerWidth(termWidth) >= LogoWidth
}

// Frame draws the bordered, padded panel around content.
func Frame(innerWidth int, content string) string {
	return frameStyle.Width(innerWidth).Render(content)
}

// Center places the panel in the middle of the terminal. When the content is
// taller than the window only the horizontal centering is applied, so the top
// of the layout stays visible instead of being clipped.
func Center(termWidth, termHeight int, panel string) string {
	if termHeight <= 0 || lipgloss.Height(panel) > termHeight {
		return lipgloss.PlaceHorizontal(termWidth, lipgloss.Center, panel)
	}
	return lipgloss.Place(termWidth, termHeight, lipgloss.Center, lipgloss.Center, panel)
}

// Logo renders the wordmark in the accent color.
func Logo(banner string) string {
	return accentStyle.Render(strings.TrimRight(banner, "\n"))
}

// Subtitle renders a short line of supporting text.
func Subtitle(text string) string {
	return subtleStyle.Render(text)
}

// Note renders body text in the muted color, wrapped to innerWidth.
func Note(innerWidth int, text string) string {
	return subtleStyle.Width(innerWidth).Render(text)
}

// Header is the top line of every step: brand, section and progress.
func Header(innerWidth, step, total int, section string) string {
	left := accentStyle.Render("infrum") +
		subtleStyle.Render(" / ") +
		subtleStyle.Render(section)
	right := subtleStyle.Render(fmt.Sprintf("%02d/%02d", step, total))

	gap := innerWidth - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

// Rule is the hairline under the header.
func Rule(innerWidth int) string {
	if innerWidth < 1 {
		return ""
	}
	return subtleStyle.Render(strings.Repeat("─", innerWidth))
}

// Title is the question of the current step, wrapped to innerWidth.
func Title(innerWidth int, text string) string {
	return titleStyle.Width(innerWidth).Render(text)
}

// Row renders one selectable row. Notes are dropped on narrow terminals so the
// list stays readable.
func Row(innerWidth int, label, note string, selected bool) string {
	marker := "  "
	name := labelStyle.Render(label)

	if selected {
		marker = accentStyle.Render("▌ ")
		name = accentStyle.Render(label)
	}

	row := marker + name
	if note != "" && innerWidth >= minWidthForNotes {
		gap := innerWidth - lipgloss.Width(row) - lipgloss.Width(note)
		if gap < 2 {
			gap = 2
		}
		row += strings.Repeat(" ", gap) + subtleStyle.Render(note)
	}
	return row
}

// KeyValue renders an aligned label/value pair for summary panels.
func KeyValue(key, value string) string {
	return subtleStyle.Render(pad(key, 12)) + labelStyle.Render(value)
}

// Input styles the text field underline.
func Input(view string) string {
	return inputStyle.MarginTop(1).Render(view)
}

// Notice renders a success or error message with a colored left bar.
func Notice(innerWidth int, text string, isError bool) string {
	color := goodStyle
	if isError {
		color = dangerStyle
	}

	bar := color.Render("▌ ")
	body := color.Width(max(innerWidth-2, 1)).Render(text)
	return lipgloss.JoinHorizontal(lipgloss.Top, bar, body)
}

// Hint is one key binding shown in the footer.
type Hint struct {
	Key   string
	Label string
}

// Hints renders the footer: every key in bold, every action muted.
func Hints(hints ...Hint) string {
	parts := make([]string, 0, len(hints))
	for _, hint := range hints {
		parts = append(parts, keyStyle.Render(hint.Key)+subtleStyle.Render(" "+hint.Label))
	}
	return strings.Join(parts, subtleStyle.Render("   "))
}

func pad(text string, width int) string {
	if len(text) >= width {
		return text
	}
	return text + strings.Repeat(" ", width-len(text))
}

func clamp(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
