package generator

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mrdyuke/infrum/domain"
)

// testLibrary builds a single-library list that renders one file into path.
func testLibrary(path, name, content string) domain.LibraryList {
	return domain.LibraryList{{
		LibName: "test",
		LibPath: domain.LibraryPaths{
			path: domain.LibraryFile{name: content},
		},
	}}
}

func TestNewGenerator(t *testing.T) {
	g, err := NewGenerator()
	if err != nil {
		t.Fatalf("NewGenerator() failed: %v", err)
	}
	if g.AppName != "MyApp" {
		t.Errorf("expected default AppName %q, got %q", "MyApp", g.AppName)
	}
	if g.TargetDir == "" {
		t.Error("expected a non-empty TargetDir")
	}
	if len(g.LibList) != 0 {
		t.Errorf("expected an empty LibList, got %d items", len(g.LibList))
	}
}

func TestValidateAppName(t *testing.T) {
	valid := []string{"myapp", "MyApp", "my-app", "my_app", "my.app.v2", "app1"}
	for _, name := range valid {
		if err := ValidateAppName(name); err != nil {
			t.Errorf("ValidateAppName(%q) = %v, want nil", name, err)
		}
	}

	cases := map[string]error{
		"":                                      ErrEmptyAppName,
		"   ":                                   ErrEmptyAppName,
		"my app":                                ErrInvalidAppName,
		"my/app":                                ErrInvalidAppName,
		`my\app`:                                ErrInvalidAppName,
		"../escape":                             ErrInvalidAppName,
		"-leading-dash":                         ErrInvalidAppName,
		"app!":                                  ErrInvalidAppName,
		"app;rm -rf /":                          ErrInvalidAppName,
		strings.Repeat("a", MaxAppNameLength+1): ErrInvalidAppName,
	}
	for name, want := range cases {
		err := ValidateAppName(name)
		if !errors.Is(err, want) {
			t.Errorf("ValidateAppName(%q) = %v, want %v", name, err, want)
		}
	}
}

func TestGenerate_EmptyAppName(t *testing.T) {
	g := &Generator{
		AppName:   "",
		TargetDir: t.TempDir(),
		LibList:   testLibrary("/", "main.go", "package main\n"),
	}

	if err := g.Generate(); !errors.Is(err, ErrEmptyAppName) {
		t.Fatalf("Generate() = %v, want ErrEmptyAppName", err)
	}
}

func TestGenerate_WhitespaceAppName(t *testing.T) {
	g := &Generator{
		AppName:   "   ",
		TargetDir: t.TempDir(),
		LibList:   testLibrary("/", "main.go", "package main\n"),
	}

	if err := g.Generate(); !errors.Is(err, ErrEmptyAppName) {
		t.Fatalf("Generate() = %v, want ErrEmptyAppName", err)
	}
}

func TestGenerate_InvalidAppName(t *testing.T) {
	names := []string{"my app", "my/app", "../escape"}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			parent := t.TempDir()
			g := &Generator{
				AppName:   name,
				TargetDir: parent,
				LibList:   testLibrary("/", "main.go", "package main\n"),
			}

			if err := g.Generate(); !errors.Is(err, ErrInvalidAppName) {
				t.Fatalf("Generate() = %v, want ErrInvalidAppName", err)
			}

			entries, err := os.ReadDir(parent)
			if err != nil {
				t.Fatalf("read parent directory: %v", err)
			}
			if len(entries) != 0 {
				t.Errorf("expected no files to be written, found %d entries", len(entries))
			}
		})
	}
}

func TestGenerate_NoLibraries(t *testing.T) {
	g := &Generator{
		AppName:   "myapp",
		TargetDir: t.TempDir(),
		LibList:   domain.LibraryList{},
	}

	if err := g.Generate(); !errors.Is(err, ErrNoLibraries) {
		t.Fatalf("Generate() = %v, want ErrNoLibraries", err)
	}
}

func TestGenerate_ExistingDirectory(t *testing.T) {
	parent := t.TempDir()
	existing := filepath.Join(parent, "myapp")
	if err := os.MkdirAll(existing, 0o755); err != nil {
		t.Fatalf("create existing directory: %v", err)
	}
	keep := filepath.Join(existing, "keep.txt")
	if err := os.WriteFile(keep, []byte("do not touch"), 0o644); err != nil {
		t.Fatalf("write sentinel file: %v", err)
	}

	g := &Generator{
		AppName:   "myapp",
		TargetDir: parent,
		LibList:   testLibrary("/", "main.go", "package main\n"),
	}

	if err := g.Generate(); !errors.Is(err, ErrTargetExists) {
		t.Fatalf("Generate() = %v, want ErrTargetExists", err)
	}

	// The existing directory must not be rolled back or modified.
	data, err := os.ReadFile(keep)
	if err != nil {
		t.Fatalf("sentinel file was removed: %v", err)
	}
	if string(data) != "do not touch" {
		t.Errorf("sentinel file was modified: %q", data)
	}
	if _, err := os.Stat(filepath.Join(existing, "main.go")); !os.IsNotExist(err) {
		t.Error("expected no files to be written into the existing directory")
	}
}

func TestGenerate_RendersTemplates(t *testing.T) {
	parent := t.TempDir()

	g := &Generator{
		AppName:   "myapp",
		TargetDir: parent,
		LibList: domain.LibraryList{{
			LibName: "core",
			LibPath: domain.LibraryPaths{
				"/": domain.LibraryFile{
					"app.conf": "name={{.AppName}}\n",
				},
				"/internal/": domain.LibraryFile{
					"handler.go": "package internal\n\nconst App = \"{{.AppName}}\"\n",
				},
			},
		}},
	}

	if err := g.Generate(); err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	projectDir := filepath.Join(parent, "myapp")

	data, err := os.ReadFile(filepath.Join(projectDir, "app.conf"))
	if err != nil {
		t.Fatalf("read app.conf: %v", err)
	}
	if string(data) != "name=myapp\n" {
		t.Errorf("app.conf = %q, want %q", data, "name=myapp\n")
	}

	data, err = os.ReadFile(filepath.Join(projectDir, "internal", "handler.go"))
	if err != nil {
		t.Fatalf("read internal/handler.go: %v", err)
	}
	if !strings.Contains(string(data), `const App = "myapp"`) {
		t.Errorf("handler.go was not rendered: %s", data)
	}

	data, err = os.ReadFile(filepath.Join(projectDir, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.Contains(string(data), "module myapp") {
		t.Errorf("go.mod does not declare the module: %s", data)
	}
}

func TestGenerate_MultipleLibraries(t *testing.T) {
	parent := t.TempDir()

	g := &Generator{
		AppName:   "multi",
		TargetDir: parent,
		LibList: domain.LibraryList{
			{
				LibName: "core",
				LibPath: domain.LibraryPaths{
					"/": domain.LibraryFile{"core.txt": "core-{{.AppName}}"},
				},
			},
			{
				LibName: "extra",
				LibPath: domain.LibraryPaths{
					"/extras/": domain.LibraryFile{"extra.txt": "extra-{{.AppName}}"},
				},
			},
		},
	}

	if err := g.Generate(); err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	projectDir := filepath.Join(parent, "multi")

	data, err := os.ReadFile(filepath.Join(projectDir, "core.txt"))
	if err != nil {
		t.Fatalf("read core.txt: %v", err)
	}
	if string(data) != "core-multi" {
		t.Errorf("core.txt = %q, want %q", data, "core-multi")
	}

	data, err = os.ReadFile(filepath.Join(projectDir, "extras", "extra.txt"))
	if err != nil {
		t.Fatalf("read extras/extra.txt: %v", err)
	}
	if string(data) != "extra-multi" {
		t.Errorf("extra.txt = %q, want %q", data, "extra-multi")
	}
}

func TestGenerate_GeneratedProjectBuilds(t *testing.T) {
	parent := t.TempDir()

	g := &Generator{
		AppName:   "buildme",
		TargetDir: parent,
		LibList: testLibrary("/", "main.go", `package main

import "fmt"

func main() {
	fmt.Println("{{.AppName}}")
}
`),
	}

	if err := g.Generate(); err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = filepath.Join(parent, "buildme")
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")

	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated project failed to build: %v\n%s", err, output)
	}
}

func TestGenerate_RollbackOnTemplateFailure(t *testing.T) {
	parent := t.TempDir()

	g := &Generator{
		AppName:   "broken",
		TargetDir: parent,
		LibList: domain.LibraryList{{
			LibName: "bad",
			LibPath: domain.LibraryPaths{
				"/": domain.LibraryFile{
					"ok.txt":   "fine",
					"bad.tmpl": "hello {{.NonExistentField}",
				},
			},
		}},
	}

	err := g.Generate()
	if err == nil {
		t.Fatal("expected an error for an invalid template")
	}
	if !strings.Contains(err.Error(), "parse template") {
		t.Errorf("unexpected error: %v", err)
	}

	if _, statErr := os.Stat(filepath.Join(parent, "broken")); !os.IsNotExist(statErr) {
		t.Errorf("expected the partial project directory to be removed, stat error: %v", statErr)
	}
}

func TestGenerate_MissingGoToolchain(t *testing.T) {
	parent := t.TempDir()
	t.Setenv("PATH", t.TempDir())

	g := &Generator{
		AppName:   "myapp",
		TargetDir: parent,
		LibList:   testLibrary("/", "main.go", "package main\n"),
	}

	err := g.Generate()
	if err == nil {
		t.Fatal("expected an error when the go toolchain is missing")
	}
	if !strings.Contains(err.Error(), "go toolchain not found") {
		t.Errorf("unexpected error: %v", err)
	}

	if _, statErr := os.Stat(filepath.Join(parent, "myapp")); !os.IsNotExist(statErr) {
		t.Error("expected no directory to be created without a go toolchain")
	}
}

func TestGenerate_ContextCancelled(t *testing.T) {
	parent := t.TempDir()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	g := &Generator{
		AppName:   "cancelled",
		TargetDir: parent,
		LibList:   testLibrary("/", "main.go", "package main\n"),
	}

	err := g.GenerateContext(ctx)
	if err == nil {
		t.Fatal("expected an error for a cancelled context")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("GenerateContext() = %v, want a context.Canceled error", err)
	}

	if _, statErr := os.Stat(filepath.Join(parent, "cancelled")); !os.IsNotExist(statErr) {
		t.Error("expected the partial project directory to be removed")
	}
}

func TestGenerate_SecondRunRefusesToOverwrite(t *testing.T) {
	parent := t.TempDir()
	g := &Generator{
		AppName:   "twice",
		TargetDir: parent,
		LibList:   testLibrary("/", "main.go", "package main\n"),
	}

	if err := g.Generate(); err != nil {
		t.Fatalf("first Generate() failed: %v", err)
	}
	if err := g.Generate(); !errors.Is(err, ErrTargetExists) {
		t.Fatalf("second Generate() = %v, want ErrTargetExists", err)
	}
}
