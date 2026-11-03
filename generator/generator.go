// Package generator renders the selected libraries into a project on disk.
//
// It is deliberately small: the domain types describe which files belong to
// which library, and this package only walks that data, expands text/template
// sources and runs the two go commands a new module needs.
package generator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"github.com/mrdyuke/infrum/domain"
)

// Generation failures that callers can match with errors.Is.
var (
	ErrEmptyAppName   = errors.New("app name is empty")
	ErrInvalidAppName = errors.New("invalid app name")
	ErrNoLibraries    = errors.New("no libraries selected")
	ErrTargetExists   = errors.New("target directory already exists")
)

const (
	// MaxAppNameLength bounds the module path and the directory name.
	MaxAppNameLength = 64

	dirPerm  = 0o755
	filePerm = 0o644
)

// appNamePattern rejects everything that would break `go mod init` or the
// filesystem: spaces, slashes, path traversal and shell characters.
var appNamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]*$`)

// Generator collects the user's answers and writes the project.
type Generator struct {
	AppName   string
	TargetDir string
	LibList   domain.LibraryList
}

func NewGenerator() (*Generator, error) {
	currDir, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	return &Generator{
		AppName:   "MyApp",
		TargetDir: currDir,
		LibList:   make(domain.LibraryList, 0, 2),
	}, nil
}

// ValidateAppName reports whether name can be used both as a directory name
// and as a Go module path.
func ValidateAppName(name string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return ErrEmptyAppName
	case len(name) > MaxAppNameLength:
		return fmt.Errorf("%w: %q is longer than %d characters", ErrInvalidAppName, name, MaxAppNameLength)
	case !appNamePattern.MatchString(name):
		return fmt.Errorf("%w: %q must start with a letter and contain only letters, digits, '.', '_' or '-'", ErrInvalidAppName, name)
	}
	return nil
}

// Generate scaffolds the project using context.Background.
func (g *Generator) Generate() error {
	return g.GenerateContext(context.Background())
}

// GenerateContext scaffolds the project below TargetDir. The go subprocesses
// are bound to ctx, so cancelling ctx (Ctrl+C in the wizard) aborts them.
//
// Generation is all-or-nothing: if any step fails, the directory created by
// this call is removed again and nothing is left behind.
func (g *Generator) GenerateContext(ctx context.Context) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}

	g.AppName = strings.TrimSpace(g.AppName)
	if err := ValidateAppName(g.AppName); err != nil {
		return err
	}
	if len(g.LibList) == 0 {
		return ErrNoLibraries
	}

	parentDir := g.TargetDir
	if parentDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("resolve working directory: %w", err)
		}
		parentDir = wd
	}

	projectDir := filepath.Join(parentDir, g.AppName)
	switch _, statErr := os.Stat(projectDir); {
	case statErr == nil:
		return fmt.Errorf("%w: %s", ErrTargetExists, projectDir)
	case !errors.Is(statErr, fs.ErrNotExist):
		return fmt.Errorf("check target directory: %w", statErr)
	}

	goBin, lookErr := exec.LookPath("go")
	if lookErr != nil {
		return fmt.Errorf("go toolchain not found in PATH: %w", lookErr)
	}

	if err := os.MkdirAll(projectDir, dirPerm); err != nil {
		return fmt.Errorf("create project directory: %w", err)
	}

	// Everything below this point may leave a partial tree behind, so roll it
	// back on failure. The directory did not exist before this call.
	defer func() {
		if err != nil {
			if cleanErr := os.RemoveAll(projectDir); cleanErr != nil {
				err = errors.Join(err, fmt.Errorf("clean up %s: %w", projectDir, cleanErr))
			}
		}
	}()

	if err := writeLibraries(projectDir, g); err != nil {
		return err
	}

	commands := [][]string{
		{"mod", "init", g.AppName},
		{"mod", "tidy"},
	}
	for _, args := range commands {
		if err := runGo(ctx, goBin, projectDir, args...); err != nil {
			return err
		}
	}

	return nil
}

// writeLibraries renders every file of every selected library into projectDir.
func writeLibraries(projectDir string, data *Generator) error {
	for _, lib := range data.LibList {
		for path, files := range lib.LibPath {
			dir := filepath.Join(projectDir, path)
			if err := os.MkdirAll(dir, dirPerm); err != nil {
				return fmt.Errorf("create directory %s: %w", dir, err)
			}

			for name, source := range files {
				if err := writeTemplate(dir, name, source, data); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// writeTemplate expands one template source and writes it as a file.
func writeTemplate(dir, name, source string, data *Generator) error {
	path := filepath.Join(dir, name)

	tmpl, err := template.New(name).Parse(source)
	if err != nil {
		return fmt.Errorf("parse template %s: %w", path, err)
	}

	var out bytes.Buffer
	if err := tmpl.Execute(&out, data); err != nil {
		return fmt.Errorf("execute template %s: %w", path, err)
	}

	if err := os.WriteFile(path, out.Bytes(), filePerm); err != nil {
		return fmt.Errorf("write file %s: %w", path, err)
	}
	return nil
}

// runGo executes a go command inside dir and folds its output into the error.
func runGo(ctx context.Context, goBin, dir string, args ...string) error {
	command := "go " + strings.Join(args, " ")

	cmd := exec.CommandContext(ctx, goBin, args...)
	cmd.Dir = dir

	output, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("%s cancelled: %w", command, ctxErr)
	}

	detail := strings.TrimSpace(string(output))
	if detail == "" {
		return fmt.Errorf("%s failed: %w", command, err)
	}
	return fmt.Errorf("%s failed: %w: %s", command, err, detail)
}
