# Changelog

All notable changes to DjongGO are documented in this file.

## [0.1.0] - 2026-12-19

### Added
- Zero-dependency Go 1.22+ core (`app.go`): `App`, `Context`, segment router (`:param`, `*`), `Group`, onion middleware pipeline, panic recovery, `Inspect()`, and graceful `Shutdown()`.
- Schema validator (`schema.go`): composable `S` builders (`String`, `Number`, `Int`, `Bool`, `Enum`, `Array`, `Object`) with unknown-key stripping and `ToJSONSchema()`.
- Authentication & 2FA (`auth.go`, `totp.go`): HMAC-SHA256 session tokens, pure-stdlib PBKDF2-SHA256 password hashing, `RequireAuth`, and RFC 6238 TOTP.
- Security middlewares (`security.go`, `static.go`, `rbac.go`): `SecureHeaders`, `Cors`, `Logger`, `CsrfProtection`, `RateLimit`, `ServeStatic` with traversal guard, `RBAC`, and constant-time `APIKeyAuth`.
- Built-in MCP server (`mcp.go`): `/__djong/mcp` (JSON-RPC 2.0) and `/__djong/llms.txt`.
- Backend batteries (`cache.go`, `jobs.go`, `events.go`, `i18n.go`, `db.go`, `env.go`, `export.go`, `testing.go`): TTL `Cache`, priority `Jobs` with retry & DLQ, wildcard `Events`, `I18n`, `DjongDB` + `DBAdapter`, `.env` loader, formula-safe `ToCSV` / `ToNDJSON`, and in-process `TestClient`.
- Toggleable plugin bundle via `App.UseDefaults(...)` (`plugins.go`).
- Extended CLI (`cmd/djonggo`): `create`, `dev`, `start`, `test`, `build:docs`, `make:*`, `secret`, `doctor`, and `info`.
- Complete 10-chapter bilingual documentation (`docs/*.md` and `docs/id/*.md`) with GitHub Pages workflow.
