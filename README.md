**Languages:** **English** | [Bahasa Indonesia](./README.id.md)

![DjongGO Logo](./assets/djonggo-logo.svg)

# DjongGO (v0.1.0)

**Zero-Dependency, Single-Binary Full-Stack Go Framework**

`DjongGO` brings the Nusantara *Djong* philosophy to Go 1.22+: **0 external dependencies** (pure Go standard library), `http.Handler` portability, segment routing, route groups, onion middleware, Zero-API RPC with composable `S` schema validation, HMAC-SHA256 + PBKDF2 Auth, RFC 6238 TOTP, RBAC, CSRF/CORS/RateLimit, TTL Cache, priority Jobs with DLQ, wildcard Events, I18n, `DjongDB`, pluggable plugins (`UseDefaults`), built-in MCP server, and auto-port HTTP listener.

## Run Tests

```bash
go test -v -race ./...
```

## Documentation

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

## Examples

- [Hello World](./examples/hello/main.go)
- [RPC & MCP Server](./examples/rpc-mcp/main.go)
- [Auth, RBAC & DjongDB](./examples/auth-db/main.go)

## License

MIT
