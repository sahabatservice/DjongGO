**Bahasa:** [English](../migration-guides.md) | **Bahasa Indonesia**

# Panduan Migrasi

DjongGO dirancang agar mudah diadopsi secara bertahap dari `net/http`, Gin, Echo, Fiber, maupun DjongJS.

## Dari `net/http`

Setiap `*djonggo.App` mengimplementasikan `http.Handler`, sehingga Anda dapat memasang handler `net/http` lama di dalam route DjongGO atau memasang DjongGO di bawah prefix pada `http.ServeMux` yang sudah ada:

```go
app.Get("/legacy/*", func(c *djonggo.Context) {
	legacyHandler.ServeHTTP(c.Writer, c.Request)
})
```

## Dari Gin / Echo / Chi

| Konsep | Gin / Echo | DjongGO |
| --- | --- | --- |
| Router | `r.GET("/u/:id", fn)` | `app.Get("/u/:id", fn)` |
| Path Param | `c.Param("id")` | `c.Params["id"]` |
| Query Param | `c.Query("q")` | `c.Query["q"]` |
| Respons JSON | `c.JSON(200, data)` | `c.JSON(200, data)` |
| Grup Route | `r.Group("/api", mw)` | `app.Group("/api", mw)` |
| Validasi | struct tags + validator | `djonggo.S.Object(...)` |
| Pengujian | `httptest.NewRecorder()` | `djonggo.NewTestClient(app)` |

## Dari DjongJS ke DjongGO

DjongGO mencerminkan konsep DjongJS secara idiomatik di Go:

- `new Djong()` setara dengan `djonggo.New("App")`
- `app.useDefaults()` setara dengan `app.UseDefaults(...)`
- `app.action(...)` setara dengan `app.Action(...)` dan `app.ActionSchema(...)`
- `S.object({ ... })` setara dengan `djonggo.S.Object(map[string]djonggo.Schema{ ... })`
- `app.plugin / disablePlugin / enablePlugin / unplug` terpetakan langsung ke metode Go
- `app.cache`, `app.jobs`, `app.events`, `app.i18n`, `app.db` tersedia sebagai field bertipe pada `*djonggo.App`
