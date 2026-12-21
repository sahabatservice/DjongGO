**Bahasa:** [English](../ui-and-offline.md) | **Bahasa Indonesia**

# UI, Template & Pola Offline

DjongGO bekerja mulus bersama paket standar `html/template` Go, penyajian aset statis, dan aplikasi web offline-first.

## Menyajikan View HTML

Gunakan `c.HTML(status, body)` bersama `html/template` untuk escaping XSS kontekstual otomatis:

```go
tmpl := template.Must(template.New("home").Parse(`<!doctype html>
<html><body><h1>{{.Title}}</h1></body></html>`))

app.Get("/", func(c *djonggo.Context) {
	var buf bytes.Buffer
	_ = tmpl.Execute(&buf, map[string]any{"Title": "Dashboard DjongGO"})
	c.HTML(http.StatusOK, buf.String())
})
```

Anda dapat membuat file view awal dengan `go run ./cmd/djonggo make:view dashboard`.

## Aset Statis dengan Penjaga Traversal

Pasang direktori statis dengan `djonggo.ServeStatic(prefix, rootDir)`. Middleware ini otomatis memblokir serangan path traversal `..`, null-byte, serta menyajikan `index.html` untuk direktori.

```go
app.Use(djonggo.ServeStatic("/assets", "./public"))
```

## Offline-First & Single-Binary Embedding

Dengan fitur `//go:embed` milik Go, HTML, CSS, Service Worker, dan manifest PWA dapat dibundel langsung ke dalam binary tunggal sambil tetap menggunakan `/__djong/rpc/<action>` untuk sinkronisasi data.

- Atur header `Cache-Control` via `c.SetHeader(...)` untuk aset statis berversi.
- Gunakan `GET /__djong/health` sebagai probe konektivitas ringan di sisi klien.
- Gunakan `djonggo.ToCSV` dan `djonggo.ToNDJSON` untuk ekspor snapshot data secara aman.
