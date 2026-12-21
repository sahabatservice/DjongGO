**Languages:** **English** | [Bahasa Indonesia](./id/routing-and-rpc.md)

# Routing & Zero-API RPC

DjongGO combines classic segment-based HTTP routing with Zero-API RPC actions and built-in Model Context Protocol (MCP) endpoints.

## HTTP Routing

Routes support static segments, `:param` placeholders, and trailing `*` wildcards. Every route handler receives a `*djonggo.Context`.

```go
app.Get("/users/:id", func(c *djonggo.Context) {
	c.JSON(http.StatusOK, map[string]any{
		"id":   c.Params["id"],
		"role": c.Query["role"],
	})
})

app.Get("/files/*", func(c *djonggo.Context) {
	c.Text(http.StatusOK, "Requested path: "+c.Params["*"])
})
```

### Route Groups

Use `app.Group(prefix, middlewares...)` to share a URL prefix and middleware chain across related routes:

```go
api := app.Group("/api/v1", app.Auth.RequireAuth())
api.Get("/profile", func(c *djonggo.Context) {
	c.JSON(http.StatusOK, map[string]any{"user": c.User})
})
```

## Zero-API RPC Actions

Register server functions directly as RPC endpoints at `POST /__djong/rpc/<name>`:

```go
schema := djonggo.S.Object(map[string]djonggo.Schema{
	"a": djonggo.S.Number(),
	"b": djonggo.S.Number(),
})

app.ActionSchema("math.add", "Add two numbers", schema, func(in map[string]any, c *djonggo.Context) (any, error) {
	return map[string]any{"sum": in["a"].(float64) + in["b"].(float64)}, nil
})
```

Unknown keys are stripped by `S.Object(...)` and invalid payloads automatically return `400 Bad Request` with structured `issues`.

## Built-In MCP Server

Call `app.EnableMCP()` (or enable it via `UseDefaults`) to expose all registered RPC actions to AI agents:

| Endpoint | Protocol | Purpose |
| --- | --- | --- |
| `GET /__djong/health` | JSON | App health, uptime, route count, and action list |
| `GET /__djong/llms.txt` | Plain Text | Human- and LLM-readable action catalog |
| `POST /__djong/mcp` | JSON-RPC 2.0 | `initialize`, `tools/list`, and `tools/call` |
