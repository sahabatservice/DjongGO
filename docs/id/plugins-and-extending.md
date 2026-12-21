**Bahasa:** [English](../plugins-and-extending.md) | **Bahasa Indonesia**

# Plugin & Ekstensi DjongGO

DjongGO menyediakan sistem plugin yang dapat dikelola saat runtime: pasang, nonaktifkan sementara, aktifkan kembali, dan lepas beserta callback teardown.

## Memasang Plugin Bawaan

Panggil `app.UseDefaults(...)` untuk memasang paket plugin standar produksi:

```go
app := djonggo.New("Layanan Saya").UseDefaults(djonggo.DefaultsOptions{
	EnableMCP:    true,
	Cors:         &djonggo.CorsOptions{AllowedOrigins: []string{"https://app.example.com"}},
	RateLimit:    &djonggo.RateLimitOptions{Max: 120, Window: time.Minute},
	StaticPrefix: "/public",
	StaticDir:    "./public",
})
```

Nama plugin terpasang: `djong:logger`, `djong:cors`, `djong:ratelimit`, `djong:csrf`, `djong:mcp`, `djong:static`.

## Membuat Plugin Kustom

```go
app.Plugin("metrics:timing", func(a *djonggo.App) func(*djonggo.App) {
	a.Use(func(c *djonggo.Context, next func()) {
		start := time.Now()
		next()
		c.SetHeader("X-Response-Time", time.Since(start).String())
	})
	return func(a *djonggo.App) {
		// Logika pembersihan saat Unplug("metrics:timing") dipanggil.
	}
})
```

## Siklus Hidup Plugin Runtime

| Metode | Efek |
| --- | --- |
| `app.Plugin(name, setup)` | Memasang atau mengganti plugin bernamakan `name` beserta route/middleware-nya |
| `app.DisablePlugin(name)` | Menangguhkan middleware plugin tanpa menghapus state |
| `app.EnablePlugin(name)` | Mengaktifkan kembali plugin yang dinonaktifkan |
| `app.Unplug(name)` | Menghapus middleware dan route plugin lalu menjalankan teardown |
| `app.ListPlugins()` | Menampilkan daftar plugin terurut beserta status aktifnya |
