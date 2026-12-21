**Languages:** **English** | [Bahasa Indonesia](./id/architecture.md)

# Architecture

DjongGO follows a modular, zero-dependency architecture where each responsibility lives in a small, auditable Go file inside package `djonggo`.

## Package Layout

| File | Responsibility |
| --- | --- |
| `app.go` | Core `App`, `Context`, segment router, route groups, plugin lifecycle, HTTP pipeline |
| `schema.go` | Composable `S` schema validator and JSON Schema exporter |
| `auth.go` | HMAC-SHA256 tokens, stdlib PBKDF2-SHA256 password hashing, `RequireAuth` |
| `totp.go` | RFC 6238 TOTP generation, verification, and `otpauth://` URI builder |
| `security.go` | `SecureHeaders`, `Cors`, `Logger`, `CsrfProtection`, `RateLimit` |
| `mcp.go` | Built-in MCP JSON-RPC 2.0 server and `/__djong/llms.txt` manifest |
| `plugins.go` | `UseDefaults` toggleable plugin bundle |
| `cache.go` | Thread-safe in-memory TTL cache with eviction |
| `jobs.go` | Priority job queue, retry backoff, Dead-Letter Queue, interval scheduler |
| `events.go` | Dot-separated wildcard event bus |
| `i18n.go` | Multi-locale translation catalogs and request locale detection |
| `rbac.go` | Role-based access control and constant-time API key auth |
| `db.go` | `DBAdapter` interface and `DjongDB` in-memory/file JSON store |
| `env.go` | `.env` file loader and typed env helpers |
| `export.go` | Formula-safe CSV and NDJSON exporters |
| `static.go` | Static file middleware with path-traversal protection |
| `testing.go` | In-process `TestClient` wrapper over `httptest` |

## Request Lifecycle

1. `ServeHTTP` wraps `http.ResponseWriter` in a `statusWriter`, parses query parameters, installs panic recovery, and enforces `MaxBodyBytes`.
2. Active global middlewares (snapshotted under read lock) execute in onion order.
3. The terminal handler checks `/__djong/health`, `/__djong/rpc/<action>`, and registered segment routes in order.
4. Unmatched requests return a clean JSON `404 Not Found` response.
