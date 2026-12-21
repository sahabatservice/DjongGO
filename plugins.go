package djonggo

import "io"

// DefaultsOptions configures the standard plugin bundle installed by UseDefaults.
type DefaultsOptions struct {
	LoggerWriter io.Writer
	Cors         *CorsOptions
	RateLimit    *RateLimitOptions
	Csrf         *CsrfOptions
	EnableMCP    bool
	StaticPrefix string
	StaticDir    string
}

// UseDefaults installs DjongGO's recommended production plugins (logger, cors,
// rate-limit, optional csrf, optional mcp, optional static) as toggleable named
// plugins so each can be disabled or unplugged at runtime.
func (a *App) UseDefaults(opts ...DefaultsOptions) *App {
	var cfg DefaultsOptions
	if len(opts) > 0 {
		cfg = opts[0]
	}

	a.Plugin("djong:logger", func(app *App) func(*App) {
		app.Use(Logger(cfg.LoggerWriter))
		return nil
	})

	corsOpts := CorsOptions{}
	if cfg.Cors != nil {
		corsOpts = *cfg.Cors
	}
	a.Plugin("djong:cors", func(app *App) func(*App) {
		app.Use(Cors(corsOpts))
		return nil
	})

	rlOpts := RateLimitOptions{}
	if cfg.RateLimit != nil {
		rlOpts = *cfg.RateLimit
	}
	a.Plugin("djong:ratelimit", func(app *App) func(*App) {
		app.Use(RateLimit(rlOpts))
		return nil
	})

	if cfg.Csrf != nil {
		csrfOpts := *cfg.Csrf
		a.Plugin("djong:csrf", func(app *App) func(*App) {
			app.Use(CsrfProtection(csrfOpts))
			return nil
		})
	}

	if cfg.EnableMCP {
		a.Plugin("djong:mcp", func(app *App) func(*App) {
			app.EnableMCP()
			return nil
		})
	}

	if cfg.StaticDir != "" {
		prefix := cfg.StaticPrefix
		if prefix == "" {
			prefix = "/public"
		}
		dir := cfg.StaticDir
		a.Plugin("djong:static", func(app *App) func(*App) {
			app.Use(ServeStatic(prefix, dir))
			return nil
		})
	}

	return a
}
