**Bahasa:** [English](./README.md) | **Bahasa Indonesia**

<div align="center">

<img src="./assets/djonggo-logo.svg" alt="Logo DjongGO" width="280" />

# DjongGO

**Framework Full-Stack Go Tanpa Dependensi Eksternal & Single-Binary**

[![CI](https://img.shields.io/github/actions/workflow/status/sahabatservice/DjongGO/ci.yml?branch=main&label=CI)](https://github.com/sahabatservice/DjongGO/actions/workflows/ci.yml)
[![Docs Pages](https://img.shields.io/github/actions/workflow/status/sahabatservice/DjongGO/pages.yml?branch=main&label=Docs%20Pages)](https://github.com/sahabatservice/DjongGO/actions/workflows/pages.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/sahabatservice/DjongGO.svg)](https://pkg.go.dev/github.com/sahabatservice/DjongGO)
[![Dependencies](https://img.shields.io/badge/Dependencies-0-16a34a)](./go.mod)
[![License](https://img.shields.io/badge/License-MIT-2563eb)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.22%2B-00add8)](https://go.dev/)

[Dokumentasi](https://sahabatservice.github.io/DjongGO/id/) · [Playground](https://sahabatservice.github.io/DjongLang/playground.html) · [Contoh](./examples/) · [Portal Ekosistem Djong](https://sahabatservice.github.io/)

</div>

---

## Ringkasan & Filosofi

`DjongGO` adalah framework web full-stack mandiri untuk Go 1.22+ yang dibangun sepenuhnya di atas pustaka standar Go dengan **0 dependensi eksternal** (`go.mod` tidak memiliki direktif `require`).

Terinspirasi dari kapal samudra *Djong* Nusantara yang dirancang untuk ketahanan jangka panjang tanpa paku besi, `DjongGO` dikompilasi menjadi satu binary statis dan mengimplementasikan antarmuka standar `net/http.Handler`. Framework ini menghindari pohon dependensi eksternal, mendukung build deterministik, dan menyediakan kontrol keamanan produksi beserta baterai backend secara bawaan.

---

## Mulai Cepat

Pasang modul Go:

```bash
go get github.com/sahabatservice/DjongGO@v0.1.0
```

Buat file minimal `main.go` dengan Zero-API RPC, validasi skema `S`, dan server MCP bawaan:

```go
package main

import (
	"log"
	"net/http"

	"github.com/sahabatservice/DjongGO"
)

func main() {
	app := djonggo.New("Halo DjongGO").UseDefaults(djonggo.DefaultsOptions{
		EnableMCP: true,
	})

	app.Get("/", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{"ok": true, "message": "Selamat datang di DjongGO"})
	})

	app.ActionSchema("greet", "Menyapa pengguna", djonggo.S.Object(map[string]djonggo.Schema{
		"name": djonggo.S.String().Min(1).Trim(),
	}), func(in map[string]any, _ *djonggo.Context) (any, error) {
		return map[string]any{"greeting": "Halo, " + in["name"].(string)}, nil
	})

	if err := app.Listen("127.0.0.1", 3000); err != nil {
		log.Fatal(err)
	}
}
```

Jalankan pengujian dengan race detector atau periksa lingkungan:

```bash
go test -v -race ./...
go run ./cmd/djonggo doctor
go run ./examples/rpc-mcp
```

---

## Kemampuan Bawaan

| Kategori | Kemampuan |
| --- | --- |
| **Inti & Routing** | Router segmen (`:param`, `*`), grup route, pipeline onion middleware, portabilitas `http.Handler`, server HTTP auto-port dengan timeout mitigasi Slowloris |
| **Zero-API RPC & Validasi** | Aksi RPC bertipe (`/__djong/rpc/<action>`) dengan validator skema `S` (`String`, `Number`, `Object`, `Trim`, `Min`, dll.) |
| **AI & Penemuan Agen** | Server MCP JSON-RPC 2.0 bawaan (`/__djong/mcp`), manifest aksi `/__djong/llms.txt`, probe kesehatan `/__djong/health` |
| **Keamanan Enterprise (5 Kontrol)** | 1. Proteksi URL SSRF (`IsSafeExternalURL`) memblokir localhost, RFC1918, CGNAT, link-local, dan IPv4-mapped IPv6<br>2. Pencabutan token (`jti`) dan lockout brute-force login (`Auth`)<br>3. Redaksi rahasia rekursif (`RedactSecrets`) untuk log terstruktur dan map<br>4. Generasi CSP nonce (`GenerateCSPNonce`) dan header HSTS (`SecureHeadersWith`)<br>5. Webhook bertanda tangan HMAC-SHA256 dengan validasi replay-window dan proteksi SSRF (`Webhooks`) |
| **Auth, Akses & Keamanan Data** | Hashing kata sandi PBKDF2-SHA256 (100.000 iterasi), token HMAC-SHA256, TOTP RFC 6238, RBAC wildcard (`NewRBAC`), `APIKeyAuth` constant-time, CSRF, CORS, rate limiting per-IP, guard path-traversal, guard formula-injection CSV |
| **Baterai Backend** | `DjongDB`, `Cache` TTL, antrean `Jobs` berprioritas dengan DLQ, wildcard `Events`, `I18n`, loader `.env` (`LoadEnv`), siklus hidup plugin (`UseDefaults`) |
| **Benchmark (`ubuntu-latest`)** | **288.983 req/s** throughput dispatch in-process (murni stdlib Go, 0 modul eksternal) |

---

## Instalasi (Windows / macOS / Linux)

**Tambahkan ke modul Go yang ada (disarankan):**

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

## Dokumentasi & Contoh

- **Dokumentasi Online:** [sahabatservice.github.io/DjongGO/id](https://sahabatservice.github.io/DjongGO/id/)
- **Contoh Siap Jalan (`examples/`):**
  - [Hello World](./examples/hello/main.go)
  - [Server RPC & MCP](./examples/rpc-mcp/main.go)
  - [Auth, RBAC & DjongDB](./examples/auth-db/main.go)
- **Bab Referensi (`docs/id/`):**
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

---

## Ekosistem Djong

Jelajahi seluruh ekosistem multi-bahasa tanpa dependensi eksternal di **[Portal Ekosistem Djong](https://sahabatservice.github.io/)**:

| Proyek | Runtime | Ringkasan | Tautan |
| --- | --- | --- | --- |
| **DjongJS** | Node.js 22+ | Framework reaktif full-stack (Signals, Zero-API RPC, SQLite, MCP) | [Repo](https://github.com/sahabatservice/DjongJS) · [Docs](https://sahabatservice.github.io/DjongJS/id/) |
| **DjongPY** | Python 3.11+ | Framework full-stack dengan ASGI 3.0, SQLite, Auth, dan MCP | [Repo](https://github.com/sahabatservice/DjongPY) · [Docs](https://sahabatservice.github.io/DjongPY/id/) |
| **DjongPHP** | PHP 8.1+ | Framework tanpa Composer dengan autoloader PSR-4, SQLite, dan MCP | [Repo](https://github.com/sahabatservice/DjongPHP) · [Docs](https://sahabatservice.github.io/DjongPHP/id/) |
| **DjongNET** | .NET 9 | Framework C# tanpa NuGet di atas .NET BCL (239.673 req/s) | [Repo](https://github.com/sahabatservice/DjongNET) · [Docs](https://sahabatservice.github.io/DjongNET/id/) |
| **DjongGO** | Go 1.22+ | Framework single-binary `http.Handler` di atas stdlib Go (288.983 req/s) | [Repo](https://github.com/sahabatservice/DjongGO) · [Docs](https://sahabatservice.github.io/DjongGO/id/) |
| **DjongRS** | Rust 1.70+ | Framework Rust aman memori murni `std` tanpa crate (2.228.849 req/s) | [Repo](https://github.com/sahabatservice/DjongRS) · [Docs](https://sahabatservice.github.io/DjongRS/id/) |
| **DjongLang** | Python 3.11+ | Bahasa `.djong` immutable-by-default dengan transpiler JS/Python/C11 | [Repo](https://github.com/sahabatservice/DjongLang) · [Docs](https://sahabatservice.github.io/DjongLang/id/) |

---

## Lisensi

[MIT](./LICENSE)
