**Languages:** **English** | [Bahasa Indonesia](./id/getting-started.md)

# Getting Started with DjongGO

[![Go Reference](https://pkg.go.dev/badge/github.com/sahabatservice/DjongGO.svg)](https://pkg.go.dev/github.com/sahabatservice/DjongGO)

`DjongGO` is a zero-dependency, batteries-included full-stack Go 1.22+ web framework built strictly on the Go standard library. It compiles into a single static binary and implements `http.Handler` for full portability.

## Requirements

- Go 1.22 or newer
- Zero external Go modules (`go.mod` contains no `require` directives)

## Quick Start

Install the module in your Go project:

```bash
go get github.com/sahabatservice/DjongGO@v0.1.0
```

```go
package main

import (
	"log"
	"net/http"

	"github.com/sahabatservice/DjongGO"
)

func main() {
	_, _ = djonggo.LoadEnv(".env")
	app := djonggo.New("Hello DjongGO").UseDefaults(djonggo.DefaultsOptions{
		EnableMCP: true,
	})

	app.Get("/", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{"ok": true, "message": "Welcome to DjongGO"})
	})

	app.ActionSchema("greet", "Greet a user", djonggo.S.Object(map[string]djonggo.Schema{
		"name": djonggo.S.String().Min(1).Trim(),
	}), func(in map[string]any, c *djonggo.Context) (any, error) {
		return map[string]any{"greeting": "Hello, " + in["name"].(string)}, nil
	})

	if err := app.Listen("127.0.0.1", 3000); err != nil {
		log.Fatal(err)
	}
}
```

## CLI Reference

| Command | Description |
| --- | --- |
| `go run ./cmd/djonggo create <dir>` | Scaffold a new DjongGO project |
| `go run ./cmd/djonggo dev` | Run app in development mode |
| `go run ./cmd/djonggo start` | Run app in production mode |
| `go run ./cmd/djonggo test` | Run test suite with race detector |
| `go run ./cmd/djonggo build:docs` | Build bilingual static docs into `dist-site/` |
| `go run ./cmd/djonggo make:route <name>` | Generate a route file |
| `go run ./cmd/djonggo make:model <name>` | Generate a Go struct model |
| `go run ./cmd/djonggo make:controller <name>` | Generate a controller |
| `go run ./cmd/djonggo make:middleware <name>` | Generate a middleware |
| `go run ./cmd/djonggo make:plugin <name>` | Generate a plugin |
| `go run ./cmd/djonggo make:module <name>` | Generate a feature module |
| `go run ./cmd/djonggo make:view <name>` | Generate an HTML view |
| `go run ./cmd/djonggo make:test <name>` | Generate a unit test file |
| `go run ./cmd/djonggo secret 32` | Generate a cryptographically random hex secret |
| `go run ./cmd/djonggo doctor` | Check Go version and zero-dependency health |
| `go run ./cmd/djonggo info` | Show DjongGO and runtime version details |

---

## Installation by Operating System

### Windows (PowerShell)
```powershell
winget install GoLang.Go
git clone https://github.com/sahabatservice/DjongGO.git
cd DjongGO
go run ./cmd/djonggo doctor
go test -v ./...
```

### macOS (Homebrew)
```bash
brew install go
git clone https://github.com/sahabatservice/DjongGO.git
cd DjongGO
go run ./cmd/djonggo doctor
go test -v -race ./...
```

### Linux (Ubuntu / Debian)
```bash
sudo apt-get update && sudo apt-get install -y golang-go git
git clone https://github.com/sahabatservice/DjongGO.git
cd DjongGO
go run ./cmd/djonggo doctor
go test -v -race ./...
```
