package screens

import (
	"context"
	"os"
	"path/filepath"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/mrdyuke/infrum/generator"
	"github.com/mrdyuke/infrum/screens/styles"
)

// generatedMsg carries the result of a generation run back to the UI.
type generatedMsg struct {
	err error
}

// ApplyScreen is the final step: review the answers and generate the project.
// Generation runs as a tea.Cmd so the interface stays responsive, which also
// makes Ctrl+C a real cancellation of the running go commands.
type ApplyScreen struct {
	generator  *generator.Generator
	parent     context.Context
	cancel     context.CancelFunc
	options    [2]string
	cursor     int
	width      int
	height     int
	spinner    spinner.Model
	generating bool
	finished   bool
	problem    string
}

func NewApplyScreen(gen *generator.Generator, parent context.Context) *ApplyScreen {
	if parent == nil {
		parent = context.Background()
	}

	return &ApplyScreen{
		generator: gen,
		parent:    parent,
		options:   [2]string{"Generate project", "Cancel"},
		spinner:   spinner.New(spinner.WithSpinner(spinner.MiniDot)),
		width:     styles.DefaultWidth,
		height:    styles.DefaultHeight,
	}
}

func (s *ApplyScreen) Init() tea.Cmd {
	return nil
}

func (s *ApplyScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = msg.Width, msg.Height

	case spinner.TickMsg:
		if !s.generating {
			return s, nil
		}
		var cmd tea.Cmd
		s.spinner, cmd = s.spinner.Update(msg)
		return s, cmd

	case generatedMsg:
		s.generating = false
		s.finished = true
		if s.cancel != nil {
			s.cancel()
			s.cancel = nil
		}
		if msg.err != nil {
			s.problem = msg.err.Error()
		}

	case tea.KeyMsg:
		if s.finished {
			return s, tea.Quit
		}
		if s.generating {
			if msg.String() == "ctrl+c" || msg.String() == "esc" {
				if s.cancel != nil {
					s.cancel()
				}
				s.problem = "Cancelling..."
			}
			return s, nil
		}

		switch msg.String() {
		case "ctrl+c", "esc":
			return s, tea.Quit
		case "up", "k":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down", "j":
			if s.cursor < len(s.options)-1 {
				s.cursor++
			}
		case "enter":
			if s.cursor != 0 {
				return s, tea.Quit
			}
			return s, s.start()
		}
	}

	return s, nil
}

// start launches generation in its own goroutine, bound to a cancelable child
// of the program context.
func (s *ApplyScreen) start() tea.Cmd {
	ctx, cancel := context.WithCancel(s.parent)
	s.cancel = cancel
	s.generating = true
	s.problem = ""

	gen := s.generator
	return tea.Batch(s.spinner.Tick, func() tea.Msg {
		return generatedMsg{err: gen.GenerateContext(ctx)}
	})
}

func (s *ApplyScreen) View() tea.View {
	inner := styles.InnerWidth(s.width)
	title := "Review and generate"
	hints := []styles.Hint{
		{Key: "up/down", Label: "move"},
		{Key: "enter", Label: "confirm"},
		{Key: "esc", Label: "quit"},
	}

	var body []string
	switch {
	case s.generating:
		title = "Generating project"
		hints = []styles.Hint{{Key: "esc", Label: "cancel"}}
		body = append(body, s.spinner.View()+" "+styles.Note(inner-2, "Writing files and resolving modules..."))
		if s.problem != "" {
			body = append(body, "", styles.Notice(inner, s.problem, true))
		}

	case s.finished && s.problem != "":
		title = "Generation failed"
		hints = []styles.Hint{{Key: "any key", Label: "exit"}}
		body = append(body,
			styles.Notice(inner, s.problem, true),
			"",
			styles.Note(inner, "The generator removed the partial directory, so no half-written project was left behind."),
		)

	case s.finished:
		title = "Project ready"
		hints = []styles.Hint{{Key: "any key", Label: "exit"}}
		body = append(body,
			styles.Notice(inner, "Scaffolding written to "+s.projectDir(), false),
			"",
			styles.Note(inner, "Run the project with: cd "+s.generator.AppName+" && go run ./cmd/api"),
		)

	default:
		body = append(body, s.summary(inner)...)
		body = append(body, "")
		for i, option := range s.options {
			body = append(body, styles.Row(inner, option, "", s.cursor == i))
		}
		if s.problem != "" {
			body = append(body, "", styles.Notice(inner, s.problem, true))
		}
	}

	view := tea.NewView(layout{
		termWidth:  s.width,
		termHeight: s.height,
		step:       4,
		section:    "Generate",
		title:      title,
		body:       body,
		hints:      hints,
	}.view())
	view.AltScreen = true
	return view
}

// summary lists the answers collected in the previous steps.
func (s *ApplyScreen) summary(inner int) []string {
	framework, driver := "", ""
	if len(s.generator.LibList) > 0 {
		framework = s.generator.LibList[0].LibName
	}
	if len(s.generator.LibList) > 1 {
		driver = s.generator.LibList[1].LibName
	}

	return []string{
		styles.KeyValue("Name", s.generator.AppName),
		styles.KeyValue("Framework", framework),
		styles.KeyValue("Driver", driver),
		styles.KeyValue("Location", truncate(s.projectDir(), inner-14)),
	}
}

// projectDir is where the project will be written.
func (s *ApplyScreen) projectDir() string {
	parent := s.generator.TargetDir
	if parent == "" {
		if wd, err := os.Getwd(); err == nil {
			parent = wd
		}
	}
	return filepath.Join(parent, s.generator.AppName)
}
