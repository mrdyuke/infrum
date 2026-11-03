package screens

import (
	"errors"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/mrdyuke/infrum/generator"
	"github.com/mrdyuke/infrum/screens/styles"
)

// AppNameScreen is step one: pick the project name. The name becomes both the
// Go module path and the directory the project is written into, so it is
// validated before the wizard moves on.
type AppNameScreen struct {
	generator  *generator.Generator
	input      textinput.Model
	nextScreen tea.Model
	term       *Terminal
	problem    string
}

func NewAppNameScreen(next tea.Model, gen *generator.Generator, term *Terminal) *AppNameScreen {
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = "my-service"
	input.CharLimit = generator.MaxAppNameLength
	// The input is two columns narrower than the text area because bubbles
	// always paints one trailing cursor cell past its width.
	input.SetWidth(styles.TextWidth(styles.DefaultWidth) - 2)
	input.Focus()

	return &AppNameScreen{
		generator:  gen,
		input:      input,
		nextScreen: next,
		term:       term,
	}
}

func (s *AppNameScreen) Init() tea.Cmd {
	return nil
}

func (s *AppNameScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.term.Resize(msg)
		s.input.SetWidth(max(12, styles.TextWidth(s.term.Width)-2))
		return s, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return s, tea.Quit
		case "enter":
			return s.submit()
		}
	}

	var cmd tea.Cmd
	s.input, cmd = s.input.Update(msg)
	return s, cmd
}

// submit validates the current value and advances when it is usable.
func (s *AppNameScreen) submit() (tea.Model, tea.Cmd) {
	name := strings.TrimSpace(s.input.Value())

	if err := generator.ValidateAppName(name); err != nil {
		if errors.Is(err, generator.ErrEmptyAppName) {
			s.problem = "A project name is required."
		} else {
			s.problem = "Start with a letter and use only letters, digits, '.', '_' or '-'."
		}
		return s, nil
	}

	s.generator.AppName = name
	s.problem = ""
	return s.nextScreen, nil
}

func (s *AppNameScreen) View() tea.View {
	textWidth := styles.TextWidth(s.term.Width)

	body := []string{
		styles.Input(textWidth, s.input.View()),
		"",
		styles.Note(textWidth, "The name is used as the Go module path and as the directory the project is generated into."),
	}
	if s.problem != "" {
		body = append(body, "", styles.Notice(textWidth, s.problem, true))
	}

	view := tea.NewView(layout{
		term:    s.term,
		step:    1,
		section: "Project",
		title:   "Name your project",
		body:    body,
		hints:   []styles.Hint{{Key: "enter", Label: "continue"}, {Key: "esc", Label: "quit"}},
	}.view())
	view.AltScreen = true
	return view
}
