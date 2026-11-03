package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"github.com/mrdyuke/infrum/generator"
	"github.com/mrdyuke/infrum/screens"
	"github.com/mrdyuke/infrum/templates"
)

// Build metadata. build.sh injects these with -ldflags "-X main.version=...".
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

const usage = `infrum - scaffold production-ready Go services

Usage:
  infrum           launch the interactive wizard
  infrum version   print build information
  infrum help      print this message
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "infrum: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version", "--version", "-v":
			fmt.Printf("infrum %s (commit %s, built %s)\n", version, commit, date)
			return nil
		case "help", "--help", "-h":
			fmt.Print(usage)
			return nil
		default:
			return fmt.Errorf("unknown command %q (run 'infrum help')", os.Args[1])
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	gen, err := generator.NewGenerator()
	if err != nil {
		return fmt.Errorf("initialize generator: %w", err)
	}

	// One shared terminal size for the whole wizard: bubble tea delivers the
	// initial WindowSizeMsg only to the current screen, and the screens form
	// a chain, not a tree, so they hand it on through this pointer.
	term := screens.NewTerminal()

	applyScreen := screens.NewApplyScreen(gen, ctx, term)
	driverScreen := screens.NewAppDriverScreen(applyScreen, templates.DriverList, gen, term)
	frameworkScreen := screens.NewAppFrameworkScreen(driverScreen, templates.FrameworkList, gen, term)
	nameScreen := screens.NewAppNameScreen(frameworkScreen, gen, term)

	if _, err := tea.NewProgram(nameScreen).Run(); err != nil {
		return fmt.Errorf("run wizard: %w", err)
	}
	return nil
}
