**Bahasa:** [English](./README.md) | **Bahasa Indonesia**

![DjongGO Logo](./assets/djonggo-logo.svg)

# DjongGO (v0.1.0)

**Framework Go Full-Stack Zero-Dependency & Single-Binary**

`DjongGO` membawa filosofi *Djong* Nusantara ke Go 1.22+: **0 dependensi eksternal** (murni standard library Go), portabilitas `http.Handler`, segment routing, grup route, onion middleware, Zero-API RPC dengan validasi skema `S`, Auth HMAC-SHA256 + PBKDF2, TOTP RFC 6238, RBAC, CSRF/CORS/RateLimit, TTL Cache, antrean Job berprioritas dengan DLQ, wildcard Events, I18n, `DjongDB`, sistem plugin (`UseDefaults`), server MCP bawaan, dan auto-port HTTP server.

## Jalankan Test

```bash
go test -v -race ./...
```

## Dokumentasi

1. [Memulai](./docs/id/getting-started.md)
2. [Routing & Zero-API RPC](./docs/id/routing-and-rpc.md)
3. [UI, Template & Offline](./docs/id/ui-and-offline.md)
4. [Baterai Backend](./docs/id/batteries-backend.md)
5. [Keamanan & Jangka Panjang](./docs/id/security-and-longevity.md)
6. [Plugin & Ekstensi](./docs/id/plugins-and-extending.md)
7. [Referensi API](./docs/id/api-reference.md)
8. [Deployment](./docs/id/deployment.md)
9. [Panduan Migrasi](./docs/id/migration-guides.md)
10. [Arsitektur](./docs/id/architecture.md)

## Contoh

- [Hello World](./examples/hello/main.go)
- [Server RPC & MCP](./examples/rpc-mcp/main.go)
- [Auth, RBAC & DjongDB](./examples/auth-db/main.go)

## Lisensi

MIT
