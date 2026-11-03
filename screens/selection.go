package screens

import (
	tea "charm.land/bubbletea/v2"
	"github.com/mrdyuke/infrum/domain"
	"github.com/mrdyuke/infrum/generator"
	"github.com/mrdyuke/infrum/screens/styles"
)

// libraryNotes are the one-line descriptions shown next to each choice. They
// live in the UI on purpose: domain.Library stays a plain name and paths pair.
var libraryNotes = map[string]string{
	"Vanilla": "net/http",
	"Gin":     "gin-gonic/gin",
	"Echo":    "labstack/echo",
	"Fiber":   "gofiber/fiber",
	"Pgx":     "jackc/pgx",
	"Gorm":    "gorm.io/gorm",
	"Sqlx":    "jmoiron/sqlx",
}

// selectionScreen is the shared picker behind steps two and three. It renders a
// library list, moves a cursor and appends the chosen library to the generator,
// which keeps both steps identical without duplicating the same 70 lines twice.
type selectionScreen struct {
	generator  *generator.Generator
	list       domain.LibraryList
	cursor     int
	step       int
	section    string
	title      string
	nextScreen tea.Model
	width      int
	height     int
}

func newSelectionScreen(next tea.Model, list domain.LibraryList, gen *generator.Generator, step int, section, title string) *selectionScreen {
	return &selectionScreen{
		generator:  gen,
		list:       list,
		step:       step,
		section:    section,
		title:      title,
		nextScreen: next,
		width:      styles.DefaultWidth,
		height:     styles.DefaultHeight,
	}
}

// NewAppFrameworkScreen is step two: choose the HTTP framework.
func NewAppFrameworkScreen(next tea.Model, list domain.LibraryList, gen *generator.Generator) *selectionScreen {
	return newSelectionScreen(next, list, gen, 2, "Framework", "Choose an HTTP framework")
}

// NewAppDriverScreen is step three: choose the database driver.
func NewAppDriverScreen(next tea.Model, list domain.LibraryList, gen *generator.Generator) *selectionScreen {
	return newSelectionScreen(next, list, gen, 3, "Database", "Choose a database driver")
}

func (s *selectionScreen) Init() tea.Cmd {
	return nil
}

func (s *selectionScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = msg.Width, msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return s, tea.Quit
		case "up", "k":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down", "j":
			if s.cursor < len(s.list)-1 {
				s.cursor++
			}
		case "enter":
			if len(s.list) == 0 {
				return s, nil
			}
			s.generator.LibList = append(s.generator.LibList, s.list[s.cursor])
			return s.nextScreen, nil
		}
	}

	return s, nil
}

func (s *selectionScreen) View() tea.View {
	inner := styles.InnerWidth(s.width)

	body := make([]string, 0, len(s.list)+1)
	for i, lib := range s.list {
		body = append(body, styles.Row(inner, lib.LibName, libraryNotes[lib.LibName], s.cursor == i))
	}
	if len(body) == 0 {
		body = append(body, styles.Note(inner, "No options are registered."))
	}

	view := tea.NewView(layout{
		termWidth:  s.width,
		termHeight: s.height,
		step:       s.step,
		section:    s.section,
		title:      s.title,
		body:       body,
		hints: []styles.Hint{
			{Key: "up/down", Label: "move"},
			{Key: "enter", Label: "select"},
			{Key: "esc", Label: "quit"},
		},
	}.view())
	view.AltScreen = true
	return view
}
