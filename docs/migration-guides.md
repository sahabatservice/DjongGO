**Languages:** **English** | [Bahasa Indonesia](./id/migration-guides.md)

# Migration Guides

DjongGO is designed for incremental adoption from `net/http`, Gin, Echo, Fiber, or DjongJS.

## From `net/http`

Every `*djonggo.App` implements `http.Handler`, so you can mount existing `net/http` handlers inside a DjongGO route or mount DjongGO under a path prefix on an existing `http.ServeMux`:

```go
app.Get("/legacy/*", func(c *djonggo.Context) {
	legacyHandler.ServeHTTP(c.Writer, c.Request)
})
```

## From Gin / Echo / Chi

| Concept | Gin / Echo | DjongGO |
| --- | --- | --- |
| Router | `r.GET("/u/:id", fn)` | `app.Get("/u/:id", fn)` |
| Path Param | `c.Param("id")` | `c.Params["id"]` |
| Query Param | `c.Query("q")` | `c.Query["q"]` |
| JSON Response | `c.JSON(200, data)` | `c.JSON(200, data)` |
| Route Group | `r.Group("/api", mw)` | `app.Group("/api", mw)` |
| Validation | struct tags + validator pkg | `djonggo.S.Object(...)` |
| Testing | `httptest.NewRecorder()` | `djonggo.NewTestClient(app)` |

## From DjongJS to DjongGO

DjongGO mirrors DjongJS concepts directly in idiomatic Go:

- `new Djong()` maps to `djonggo.New("App")`
- `app.useDefaults()` maps to `app.UseDefaults(...)`
- `app.action(...)` maps to `app.Action(...)` and `app.ActionSchema(...)`
- `S.object({ ... })` maps to `djonggo.S.Object(map[string]djonggo.Schema{ ... })`
- `app.plugin / disablePlugin / enablePlugin / unplug` map 1-to-1 to Go methods
- `app.cache`, `app.jobs`, `app.events`, `app.i18n`, `app.db` are available as typed fields on `*djonggo.App`
