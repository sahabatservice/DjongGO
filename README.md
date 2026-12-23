**Languages:** **English** | [Bahasa Indonesia](./README.id.md)

<div align="center">

<img src="./assets/djonggo-logo.svg" alt="DjongGO Logo" width="280" />

# DjongGO

**Zero-Dependency, Single-Binary Full-Stack Go Framework**

[![CI](https://img.shields.io/github/actions/workflow/status/sahabatservice/DjongGO/ci.yml?branch=main&label=CI)](https://github.com/sahabatservice/DjongGO/actions/workflows/ci.yml)
[![Docs Pages](https://img.shields.io/github/actions/workflow/status/sahabatservice/DjongGO/pages.yml?branch=main&label=Docs%20Pages)](https://github.com/sahabatservice/DjongGO/actions/workflows/pages.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/sahabatservice/DjongGO.svg)](https://pkg.go.dev/github.com/sahabatservice/DjongGO)
[![Dependencies](https://img.shields.io/badge/Dependencies-0-16a34a)](./go.mod)
[![License](https://img.shields.io/badge/License-MIT-2563eb)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.22%2B-00add8)](https://go.dev/)

[Docs](https://sahabatservice.github.io/DjongGO/) · [Playground](https://sahabatservice.github.io/DjongLang/playground.html) · [Examples](./examples/) · [Djong Ecosystem Portal](https://sahabatservice.github.io/)

</div>

---

## Overview & Philosophy

`DjongGO` is a self-contained full-stack web framework for Go 1.22+ built strictly on the Go standard library with **0 external dependencies** (`go.mod` contains no `require` directives).

Inspired by the Nusantara *Djong* ocean-going vessels designed for structural longevity without iron fasteners, `DjongGO` compiles into a single static binary and implements the standard `net/http.Handler` interface. It avoids external dependency trees, supports deterministic builds, and ships with production security controls and backend batteries out of the box.

---

## Quick Start

Install the Go module:

```bash
go get github.com/sahabatservice/DjongGO@v0.1.0
```

Create a minimal `main.go` with Zero-API RPC, `S` schema validation, and the built-in MCP server:

```go
package main

import (
	"log"
	"net/http"

	"github.com/sahabatservice/DjongGO"
)

func main() {
	app := djonggo.New("Hello DjongGO").UseDefaults(djonggo.DefaultsOptions{
		EnableMCP: true,
	})

	app.Get("/", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{"ok": true, "message": "Welcome to DjongGO"})
	})

	app.ActionSchema("greet", "Greet a user", djonggo.S.Object(map[string]djonggo.Schema{
		"name": djonggo.S.String().Min(1).Trim(),
	}), func(in map[string]any, _ *djonggo.Context) (any, error) {
		return map[string]any{"greeting": "Hello, " + in["name"].(string)}, nil
	})

	if err := app.Listen("127.0.0.1", 3000); err != nil {
		log.Fatal(err)
	}
}
```

Run tests with the race detector or inspect the environment:

```bash
go test -v -race ./...
go run ./cmd/djonggo doctor
go run ./examples/rpc-mcp
```

---

## Built-in Capabilities

| Category | Capabilities |
| --- | --- |
| **Core & Routing** | Segment router (`:param`, `*`), route groups, onion middleware pipeline, `http.Handler` portability, auto-port HTTP server with Slowloris timeouts |
| **Zero-API RPC & Validation** | Typed RPC actions (`/__djong/rpc/<action>`) with composable `S` schema validator (`String`, `Number`, `Object`, `Trim`, `Min`, etc.) |
| **AI & Agent Discovery** | Built-in JSON-RPC 2.0 MCP server (`/__djong/mcp`), `/__djong/llms.txt` action manifest, `/__djong/health` probe |
| **Enterprise Security (5 Controls)** | 1. SSRF URL guard (`IsSafeExternalURL`) blocking localhost, RFC1918, CGNAT, link-local, and IPv4-mapped IPv6<br>2. Token revocation (`jti`) and brute-force login lockout (`Auth`)<br>3. Recursive secret redaction (`RedactSecrets`) for structured logs and maps<br>4. CSP nonce generation (`GenerateCSPNonce`) and HSTS headers (`SecureHeadersWith`)<br>5. Signed HMAC-SHA256 webhooks with replay-window check and SSRF guard (`Webhooks`) |
| **Auth, Access & Data Safety** | PBKDF2-SHA256 password hashing (100,000 iterations), HMAC-SHA256 tokens, RFC 6238 TOTP, wildcard RBAC (`NewRBAC`), constant-time `APIKeyAuth`, CSRF, CORS, per-IP rate limiting, path-traversal guard, CSV formula-injection guard |
| **Backend Batteries** | `DjongDB`, TTL `Cache`, priority `Jobs` queue with DLQ, wildcard `Events`, `I18n`, `.env` loader (`LoadEnv`), toggleable plugin lifecycle (`UseDefaults`) |
| **Benchmark (`ubuntu-latest`)** | **288,983 req/s** in-process dispatch throughput (pure Go stdlib, 0 external modules) |

---

## Installation (Windows / macOS / Linux)

**Add to an existing Go module (recommended):**

```bash
go get github.com/sahabatservice/DjongGO@v0.1.0
```

**Windows (PowerShell):**

```powershell
winget install GoLang.Go
git clone https://github.com/sahabatservice/DjongGO.git
cd DjongGO
go run ./cmd/djonggo doctor
go test -v ./...
```

**macOS (Homebrew):**

```bash
brew install go
git clone https://github.com/sahabatservice/DjongGO.git
cd DjongGO
go run ./cmd/djonggo doctor
go test -v -race ./...
```

**Linux (Ubuntu / Debian):**

```bash
sudo apt-get update && sudo apt-get install -y golang-go git
git clone https://github.com/sahabatservice/DjongGO.git
cd DjongGO
go run ./cmd/djonggo doctor
go test -v -race ./...
```

---

## Documentation & Examples

- **Hosted Documentation:** [sahabatservice.github.io/DjongGO](https://sahabatservice.github.io/DjongGO/)
- **Runnable Examples (`examples/`):**
  - [Hello World](./examples/hello/main.go)
  - [RPC & MCP Server](./examples/rpc-mcp/main.go)
  - [Auth, RBAC & DjongDB](./examples/auth-db/main.go)
- **Reference Chapters (`docs/`):**
  1. [Getting Started](./docs/getting-started.md)
  2. [Routing & Zero-API RPC](./docs/routing-and-rpc.md)
  3. [UI, Templates & Offline](./docs/ui-and-offline.md)
  4. [Backend Batteries](./docs/batteries-backend.md)
  5. [Security & Longevity](./docs/security-and-longevity.md)
  6. [Plugins & Extending](./docs/plugins-and-extending.md)
  7. [API Reference](./docs/api-reference.md)
  8. [Deployment](./docs/deployment.md)
  9. [Migration Guides](./docs/migration-guides.md)
  10. [Architecture](./docs/architecture.md)

---

## Djong Ecosystem

Explore the full zero-dependency multi-language ecosystem at the **[Djong Ecosystem Portal](https://sahabatservice.github.io/)**:

| Project | Runtime | Summary | Links |
| --- | --- | --- | --- |
| **DjongJS** | Node.js 22+ | Full-stack reactive framework (Signals, Zero-API RPC, SQLite, MCP) | [Repo](https://github.com/sahabatservice/DjongJS) · [Docs](https://sahabatservice.github.io/DjongJS/) |
| **DjongPY** | Python 3.11+ | Full-stack framework with ASGI 3.0, SQLite, Auth, and MCP | [Repo](https://github.com/sahabatservice/DjongPY) · [Docs](https://sahabatservice.github.io/DjongPY/) |
| **DjongPHP** | PHP 8.1+ | Zero-Composer framework with PSR-4 autoloader, SQLite, and MCP | [Repo](https://github.com/sahabatservice/DjongPHP) · [Docs](https://sahabatservice.github.io/DjongPHP/) |
| **DjongNET** | .NET 9 | Zero-NuGet C# framework on .NET BCL (239,673 req/s) | [Repo](https://github.com/sahabatservice/DjongNET) · [Docs](https://sahabatservice.github.io/DjongNET/) |
| **DjongGO** | Go 1.22+ | Single-binary `http.Handler` framework on Go stdlib (288,983 req/s) | [Repo](https://github.com/sahabatservice/DjongGO) · [Docs](https://sahabatservice.github.io/DjongGO/) |
| **DjongRS** | Rust 1.70+ | Pure-`std` memory-safe framework with zero crates (2,228,849 req/s) | [Repo](https://github.com/sahabatservice/DjongRS) · [Docs](https://sahabatservice.github.io/DjongRS/) |
| **DjongLang** | Python 3.11+ | Immutable-by-default `.djong` language with JS/Python/C11 transpiler | [Repo](https://github.com/sahabatservice/DjongLang) · [Docs](https://sahabatservice.github.io/DjongLang/) |

---

## License

[MIT](./LICENSE)
