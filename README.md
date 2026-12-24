# Infrum

[![Architecture diagram](https://gitdiagram.com/diagram-badge.svg)](https://gitdiagram.com/mrdyuke/infrum?utm_source=readme&utm_medium=badge)

Infrum is a terminal wizard that scaffolds a complete Go service: a web framework, a PostgreSQL driver, a clean layered layout, a Dockerfile, a Makefile and a first test. It is a single binary, it has no configuration file, and it asks four questions.

## What it does

Run `infrum`, answer four questions, and get a project that compiles:

1. **Project name** - used as the Go module path and as the target directory.
2. **HTTP framework** - Vanilla `net/http`, Gin, Echo or Fiber.
3. **Database driver** - pgx, GORM or sqlx.
4. **Review** - confirm, and the generator writes the files, runs `go mod init`, runs `go mod tidy` and reports the result.

Everything is written from embedded templates. The resulting project uses a layered layout (domain, usecases, routes, repository), has a `User` CRUD example, graceful shutdown, config loading, tests for the business rules, a multi-stage Dockerfile and a Makefile.

## Philosophy: Infrum is a template engine, not just a generator

A normal scaffolder hardcodes its output in Go functions and you have to edit Go code to change a line of YAML. Infrum does the opposite:

- The **domain is four types** (`Library`, `LibraryPaths`, `LibraryFile`, `LibraryList`). There is no framework registry, no plugin interface, no builder.
- A **template package is data**. Every file is an embedded `.tmpl` mapped to a destination path in one `domain.LibraryPaths` literal. Adding a file means adding a map entry.
- The **engine is about 200 lines**. It walks the selected libraries, expands `text/template` with the app name and writes files. It knows nothing about Gin or pgx.
- The **UI is a chain**. Each screen returns the next screen; there is no central state machine.

The consequence is that the interesting part of the project is the templates, and contributing to Infrum is mostly writing the code you would want to receive.

## Supported frameworks and drivers

Frameworks:

| Name | Router | Notes |
| --- | --- | --- |
| Vanilla | `net/http` | `ServeMux` method patterns, no dependencies |
| Gin | `github.com/gin-gonic/gin` | release mode in production, `ShouldBindJSON` |
| Echo | `github.com/labstack/echo/v4` | middleware logger and recover |
| Fiber | `github.com/gofiber/fiber/v2` | fasthttp based |

Drivers (all PostgreSQL):

| Name | Package | Notes |
| --- | --- | --- |
| Pgx | `github.com/jackc/pgx/v5/pgxpool` | connection pool, `RETURNING` queries |
| GORM | `gorm.io/gorm` | model struct and `AutoMigrate` |
| Sqlx | `github.com/jmoiron/sqlx` | `lib/pq` under the hood |

Frameworks and drivers are combined freely: 4 x 3 = 12 different projects.

## What gets generated

```
my-service/
├── cmd/api/main.go                     # wiring: config, repository, routes, shutdown
├── config/config.go                    # env based configuration
├── internal/
│   ├── domain/domain.go                # entities, request types, UseCases and Repo interfaces
│   ├── repository/postgres/postgres.go # the selected driver
│   ├── routes/routes.go                # HTTP handlers for the selected framework
│   └── usecases/
│       ├── usecases.go                 # business rules
│       └── usecases_test.go            # tests with an in-memory fake repository
├── Dockerfile                          # multi-stage, alpine runtime, non-root user
├── Makefile                            # build, run, test, vet, fmt, tidy, clean
├── .env                                # ready to run locally
├── .env.example                        # committed configuration template
├── .gitignore
└── go.mod
```

The generated service expects a `users` table:

```sql
CREATE TABLE users (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL,
    email      text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
```

With GORM, `PostgresRepo.AutoMigrate()` creates it for you instead.

## Installation

### Method 1: pre-built binary (recommended)

Release binaries are plain executables, so a single `curl` downloads the tool directly using the standard `-L`/`-o` flags:

```bash
curl -L -o infrum https://github.com/mrdyuke/infrum/releases/latest/download/infrum-linux-amd64
chmod +x infrum
sudo mv infrum /usr/local/bin/
infrum version
```

If you would rather not use `sudo`, move the binary to a directory that is already on your `PATH`:

```bash
mkdir -p ~/.local/bin
mv infrum ~/.local/bin/
```

Other platforms use the matching asset name from the [releases page](https://github.com/mrdyuke/infrum/releases): `infrum-linux-arm64`, `infrum-darwin-amd64`, `infrum-darwin-arm64` or `infrum-windows-amd64.exe`. Replace `linux-amd64` in the URL above with the name you need.

### Method 2: go install

If you already have Go 1.26 or newer:

```bash
go install github.com/mrdyuke/infrum@latest
```

`go install` puts the binary in `$(go env GOPATH)/bin`, which should be on your `PATH`.

### Build from source

```bash
git clone https://github.com/mrdyuke/infrum.git
cd infrum
go build -ldflags "-X main.version=dev" -o infrum .
./infrum
```

To produce the same binaries that are attached to a release, run the build script. It writes `infrum-linux-amd64`, `infrum-linux-arm64`, `infrum-darwin-amd64`, `infrum-darwin-arm64` and `infrum-windows-amd64.exe` into `dist/`, with the version injected through `-X main.version`:

```bash
./build.sh                 # default version, currently 0.1.0
VERSION=0.2.0 ./build.sh   # explicit version
./dist/infrum-linux-amd64 version
```

## Usage

```bash
infrum            # launch the wizard in the current directory
infrum version    # print version, commit and build date
infrum help       # print usage
```

Keys:

| Key | Action |
| --- | --- |
| `up`, `k` | move the selection up |
| `down`, `j` | move the selection down |
| `enter` | confirm the step |
| `esc`, `ctrl+c` | quit, or cancel a running generation |

The project is created in `./<name>`. Generation is all-or-nothing: if any step fails, including `go mod tidy`, the partially written directory is deleted and the error is shown in the wizard. If you cancel with `esc` while generation is running, the `go` subprocesses are killed through their context and the directory is removed as well.

## How to add a new framework

A framework is a folder of templates plus one Go file. For example, for Chi:

1. **Create the template files** in `templates/frameworks/chi/`. Copy the set from an existing framework (`main.tmpl`, `routes.tmpl`, `config.tmpl`, `domain.tmpl`, `usecases.tmpl`, `usecases_test.tmpl`, `env.tmpl`, `env.example.tmpl`, `gitignore.tmpl`, `Dockerfile.tmpl`, `Makefile.tmpl`) and adapt `main.tmpl` and `routes.tmpl`. Templates are expanded with the `Generator`, so `{{.AppName}}` is the module path.

2. **Describe the library** in `templates/frameworks/chi/chi.go`:

```go
package chi

import (
	_ "embed"

	"github.com/mrdyuke/infrum/domain"
)

var Paths = domain.LibraryPaths{
	"/":                   domain.LibraryFile{".env": envTemplate, ".env.example": envExampleTemplate, ".gitignore": gitignoreTemplate, "Dockerfile": dockerfileTemplate, "Makefile": makefileTemplate},
	"/cmd/api/":           domain.LibraryFile{"main.go": mainTemplate},
	"/config/":            domain.LibraryFile{"config.go": configTemplate},
	"/internal/domain/":   domain.LibraryFile{"domain.go": domainTemplate},
	"/internal/routes/":   domain.LibraryFile{"routes.go": routesTemplate},
	"/internal/usecases/": domain.LibraryFile{"usecases.go": usecasesTemplate, "usecases_test.go": usecasesTestTemplate},
}

//go:embed main.tmpl
var mainTemplate string

// ...one embed per template file...

var Chi = domain.Library{
	LibName: "Chi",
	LibPath: Paths,
}
```

3. **Register it** in `templates/templates.go`:

```go
var FrameworkList = domain.LibraryList{
	vanilla.Vanilla,
	gin.Gin,
	echo.Echo,
	fiber.Fiber,
	chi.Chi, // shown as the last entry of step 2
}
```

4. **Add a label** to `libraryNotes` in `screens/selection.go` if you want a short description next to the name in the list.

5. Run `go build ./...` and generate a project with the new framework. Drivers follow the same pattern in `templates/drivers/` and are registered in `DriverList`.

No engine changes are needed, which is the point of the design.

## Project structure

```
infrum/
├── main.go                  # CLI entry point and screen wiring
├── domain/
│   └── domain.go            # Library, LibraryPaths, LibraryFile, LibraryList
├── generator/
│   ├── generator.go         # validate, render, roll back
│   └── generator_test.go    # unit tests using t.TempDir()
├── screens/
│   ├── app_name.go          # step 1: project name
│   ├── selection.go         # steps 2 and 3: framework and driver pickers
│   ├── apply.go             # step 4: summary, async generation, cancellation
│   ├── layout.go            # shared frame, spacing, centering
│   ├── styles/
│   │   └── styles.go        # palette, measurements, render helpers
│   └── logo/
│       ├── logo.go
│       └── logo.tmpl
├── templates/
│   ├── templates.go         # FrameworkList and DriverList
│   ├── frameworks/{vanilla,gin,echo,fiber}/
│   └── drivers/{pgx,gorm,sqlx}/
├── build.sh                 # cross-compilation and release archives
├── Taskfile.yml             # optional task runner shortcuts
├── go.mod
└── LICENSE
```

Reading order for new contributors: `domain/domain.go`, then one template package, then `generator/generator.go`, then the screens.

## Development

```bash
go build ./...     # compile
go vet ./...       # static checks
go test ./...      # unit tests, including generation in t.TempDir()
./build.sh         # release binaries for linux, macOS and windows
```

With [Task](https://taskfile.dev) installed, `task --list` shows the shortcuts (`task all` runs vet, fmt, lint, test and build).

The generator tests cover validation, an existing target directory, template rendering, multiple libraries, rollback on template and toolchain failures, context cancellation and a full build of a generated project. They call the real `go` binary, so they require a Go toolchain in `PATH` but no database and no network.

Version metadata is injected at build time:

```bash
go build -ldflags "-X main.version=dev -X main.commit=$(git rev-parse --short HEAD) -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" .
```

`infrum version` prints exactly what was injected.

## Known limitations

- **The Go toolchain must be installed.** Infrum runs `go mod init` and `go mod tidy` in the generated project. Without `go` in `PATH`, generation fails before anything is written.
- **The first generation needs network access**, because `go mod tidy` downloads the framework and driver modules. Later runs use the module cache.
- **Project names are single module paths.** Names must start with a letter and may only contain letters, digits, `.`, `_` and `-`. Slashes are rejected, so `github.com/you/service` is not supported as a name yet.
- **PostgreSQL only.** The repository layer and the `.env` file assume PostgreSQL.
- **No migrations are generated.** Create the `users` table yourself, or call `AutoMigrate` when using GORM.
- **The wizard moves forward only.** There is no "back" key; restart the wizard to change an earlier answer.
- **Templates are compiled into the binary.** Editing a `.tmpl` file requires a rebuild.
- **The UI needs a real terminal.** The alt-screen interface is not designed for piped or non-TTY execution.
- Only the four listed frameworks and three drivers are supported. Adding more is deliberately a template-only change.

## Contributing

Issues and pull requests are welcome. Keep the design constraints in mind: the domain stays four types, the generator stays data-driven, and features that need a plugin system are probably out of scope.

Please run `gofmt`, `go vet ./...` and `go test ./...` before opening a pull request.

## License

[MIT](LICENSE)
