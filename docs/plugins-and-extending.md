**Languages:** **English** | [Bahasa Indonesia](./id/plugins-and-extending.md)

# Plugins & Extending DjongGO

DjongGO features a runtime-manageable plugin system with install, disable, re-enable, and clean unplugging with teardown callbacks.

## Installing Default Plugins

Call `app.UseDefaults(...)` to install the standard production plugin suite:

```go
app := djonggo.New("My Service").UseDefaults(djonggo.DefaultsOptions{
	EnableMCP:    true,
	Cors:         &djonggo.CorsOptions{AllowedOrigins: []string{"https://app.example.com"}},
	RateLimit:    &djonggo.RateLimitOptions{Max: 120, Window: time.Minute},
	StaticPrefix: "/public",
	StaticDir:    "./public",
})
```

Installed plugin names: `djong:logger`, `djong:cors`, `djong:ratelimit`, `djong:csrf`, `djong:mcp`, `djong:static`.

## Authoring Custom Plugins

```go
app.Plugin("metrics:timing", func(a *djonggo.App) func(*djonggo.App) {
	a.Use(func(c *djonggo.Context, next func()) {
		start := time.Now()
		next()
		c.SetHeader("X-Response-Time", time.Since(start).String())
	})
	return func(a *djonggo.App) {
		// Teardown logic when Unplug("metrics:timing") is called.
	}
})
```

## Runtime Plugin Lifecycle

| Method | Effect |
| --- | --- |
| `app.Plugin(name, setup)` | Installs or replaces a named plugin and tags its routes/middleware |
| `app.DisablePlugin(name)` | Suspends the plugin's middleware without tearing down state |
| `app.EnablePlugin(name)` | Re-activates a disabled plugin |
| `app.Unplug(name)` | Removes the plugin's middleware and routes, then runs teardown |
| `app.ListPlugins()` | Lists installed plugins sorted by name with enabled state |
