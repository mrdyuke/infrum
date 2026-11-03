package screens

import (
	tea "charm.land/bubbletea/v2"
	"github.com/mrdyuke/infrum/screens/styles"
)

// Terminal carries the terminal size for the whole wizard. Bubble Tea sends
// the initial WindowSizeMsg only to the model that is current when the
// program starts, so later screens in the chain would otherwise render with
// the 80x24 defaults. The screens share one value through a pointer: it is
// terminal geometry, not wizard state, and no screen keeps its own copy.
type Terminal struct {
	Width  int
	Height int
}

// NewTerminal returns a Terminal with the size to render before the program
// reports the real one.
func NewTerminal() *Terminal {
	return &Terminal{Width: styles.DefaultWidth, Height: styles.DefaultHeight}
}

// Resize stores the size reported by a tea.WindowSizeMsg.
func (t *Terminal) Resize(msg tea.WindowSizeMsg) {
	t.Width, t.Height = msg.Width, msg.Height
}
