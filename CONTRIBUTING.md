# Contributing to DjongGO

Thank you for your interest in contributing to DjongGO.

## Core Principles

1. **Zero External Dependencies**: DjongGO must rely strictly on the Go standard library (Go 1.22+). Pull requests adding external `require` entries to `go.mod` will not be accepted.
2. **Clarity & Auditability**: Keep package files focused, idiomatic, and documented with Go doc comments on all exported symbols.
3. **Security by Default**: Preserve OWASP headers, constant-time secret comparisons, path-traversal guards, and formula-injection guards.
4. **Tests Required**: Every new feature or bug fix must include unit tests in `djong_test.go` passing under `go test -v -race ./...`.

## Workflow

1. Fork the repository and create a topic branch.
2. Run `go test -v -race ./...` and `go vet ./...`.
3. Update both English (`docs/*.md`) and Indonesian (`docs/id/*.md`) documentation when adding user-facing features.
4. Open a pull request with a clear summary of your changes.
