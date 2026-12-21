**Languages:** **English** | [Bahasa Indonesia](./id/ui-and-offline.md)

# UI, Templates & Offline Patterns

DjongGO pairs cleanly with Go's standard `html/template` package, static asset serving, and progressive offline-first web applications.

## Serving HTML Views

Use `c.HTML(status, body)` with `html/template` for automatic contextual XSS escaping:

```go
tmpl := template.Must(template.New("home").Parse(`<!doctype html>
<html><body><h1>{{.Title}}</h1></body></html>`))

app.Get("/", func(c *djonggo.Context) {
	var buf bytes.Buffer
	_ = tmpl.Execute(&buf, map[string]any{"Title": "DjongGO Dashboard"})
	c.HTML(http.StatusOK, buf.String())
})
```

You can scaffold starter HTML views with `go run ./cmd/djonggo make:view dashboard`.

## Static Assets with Traversal Guard

Mount a static directory with `djonggo.ServeStatic(prefix, rootDir)`. It automatically blocks `..` path traversal, null-byte attacks, and serves `index.html` for directory paths.

```go
app.Use(djonggo.ServeStatic("/assets", "./public"))
```

## Offline-First & Single-Binary Embedding

Because Go supports `//go:embed`, you can bundle HTML, CSS, Service Worker scripts, and PWA manifests directly inside your compiled binary while keeping dynamic API calls routed through `/__djong/rpc/<action>`.

- Use `Cache-Control` headers via `c.SetHeader(...)` for immutable versioned assets.
- Use `GET /__djong/health` as a lightweight connectivity probe for client-side offline sync queues.
- Use `djonggo.ToCSV` and `djonggo.ToNDJSON` to export offline-ready snapshots safely.
