**Bahasa:** [English](../getting-started.md) | **Bahasa Indonesia**

# Memulai DjongGO

[![Go Reference](https://pkg.go.dev/badge/github.com/sahabatservice/DjongGO.svg)](https://pkg.go.dev/github.com/sahabatservice/DjongGO)

`DjongGO` adalah framework web Go 1.22+ full-stack dengan **0 dependensi eksternal**, dibangun murni di atas standard library Go. Aplikasi dikompilasi menjadi satu binary statis dan mengimplementasikan `http.Handler` agar portabel di berbagai lingkungan.

## Persyaratan

- Go 1.22 atau lebih baru
- Nol modul Go eksternal (`go.mod` tanpa directive `require`)

## Mulai Cepat

Pasang modul pada proyek Go Anda:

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
	app := djonggo.New("Halo DjongGO").UseDefaults(djonggo.DefaultsOptions{
		EnableMCP: true,
	})

	app.Get("/", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{"ok": true, "message": "Selamat datang di DjongGO"})
	})

	app.ActionSchema("greet", "Sapa pengguna", djonggo.S.Object(map[string]djonggo.Schema{
		"name": djonggo.S.String().Min(1).Trim(),
	}), func(in map[string]any, c *djonggo.Context) (any, error) {
		return map[string]any{"greeting": "Halo, " + in["name"].(string)}, nil
	})

	if err := app.Listen("127.0.0.1", 3000); err != nil {
		log.Fatal(err)
	}
}
```

## Referensi CLI

| Perintah | Deskripsi |
| --- | --- |
| `go run ./cmd/djonggo create <dir>` | Buat proyek DjongGO baru |
| `go run ./cmd/djonggo dev` | Jalankan aplikasi dalam mode pengembangan |
| `go run ./cmd/djonggo start` | Jalankan aplikasi dalam mode produksi |
| `go run ./cmd/djonggo test` | Jalankan test suite dengan race detector |
| `go run ./cmd/djonggo build:docs` | Bangun situs dokumentasi dwibahasa ke `dist-site/` |
| `go run ./cmd/djonggo make:route <name>` | Generate file route |
| `go run ./cmd/djonggo make:model <name>` | Generate struct model Go |
| `go run ./cmd/djonggo make:controller <name>` | Generate controller |
| `go run ./cmd/djonggo make:middleware <name>` | Generate middleware |
| `go run ./cmd/djonggo make:plugin <name>` | Generate plugin |
| `go run ./cmd/djonggo make:module <name>` | Generate modul fitur |
| `go run ./cmd/djonggo make:view <name>` | Generate view HTML |
| `go run ./cmd/djonggo make:test <name>` | Generate file unit test |
| `go run ./cmd/djonggo secret 32` | Generate secret hex acak kriptografis |
| `go run ./cmd/djonggo doctor` | Cek versi Go dan kesehatan zero-dependency |
| `go run ./cmd/djonggo info` | Tampilkan versi DjongGO dan runtime |

---

## Instalasi Berdasarkan Sistem Operasi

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
