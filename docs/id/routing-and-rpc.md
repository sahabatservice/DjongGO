**Bahasa:** [English](../routing-and-rpc.md) | **Bahasa Indonesia**

# Routing & Zero-API RPC

DjongGO menggabungkan routing HTTP berbasis segmen dengan aksi Zero-API RPC serta endpoint Model Context Protocol (MCP) bawaan.

## Routing HTTP

Route mendukung segmen statis, parameter `:param`, dan wildcard `*`. Setiap handler menerima `*djonggo.Context`.

```go
app.Get("/users/:id", func(c *djonggo.Context) {
	c.JSON(http.StatusOK, map[string]any{
		"id":   c.Params["id"],
		"role": c.Query["role"],
	})
})

app.Get("/files/*", func(c *djonggo.Context) {
	c.Text(http.StatusOK, "Path diminta: "+c.Params["*"])
})
```

### Grup Route

Gunakan `app.Group(prefix, middlewares...)` untuk berbagi prefix URL dan middleware:

```go
api := app.Group("/api/v1", app.Auth.RequireAuth())
api.Get("/profile", func(c *djonggo.Context) {
	c.JSON(http.StatusOK, map[string]any{"user": c.User})
})
```

## Aksi Zero-API RPC

Daftarkan fungsi server secara langsung sebagai endpoint RPC di `POST /__djong/rpc/<name>`:

```go
schema := djonggo.S.Object(map[string]djonggo.Schema{
	"a": djonggo.S.Number(),
	"b": djonggo.S.Number(),
})

app.ActionSchema("math.add", "Jumlahkan dua angka", schema, func(in map[string]any, c *djonggo.Context) (any, error) {
	return map[string]any{"sum": in["a"].(float64) + in["b"].(float64)}, nil
})
```

Field yang tidak dideklarasikan dihapus otomatis oleh `S.Object(...)`, dan payload yang tidak valid mengembalikan `400 Bad Request` beserta daftar `issues`.

## Server MCP Bawaan

Panggil `app.EnableMCP()` (atau aktifkan melalui `UseDefaults`) untuk mengekspos seluruh aksi RPC ke agen AI:

| Endpoint | Protokol | Fungsi |
| --- | --- | --- |
| `GET /__djong/health` | JSON | Status kesehatan, uptime, jumlah route, dan daftar aksi |
| `GET /__djong/llms.txt` | Teks Biasa | Katalog aksi yang mudah dibaca manusia dan LLM |
| `POST /__djong/mcp` | JSON-RPC 2.0 | `initialize`, `tools/list`, dan `tools/call` |
