// Package djonggo provides a zero-dependency, batteries-included full-stack Go
// web framework built strictly on the Go standard library (Go 1.22+).
//
// The package is split into small files:
//
//	app.go       core App, Context, routing, plugins and the HTTP pipeline
//	auth.go      HMAC session tokens and PBKDF2 password hashing
//	security.go  SecureHeaders, Cors, Logger, CsrfProtection and RateLimit
//	plugins.go   built-in plugins and App.UseDefaults
//	schema.go    schema validator with JSON Schema export
//	cache.go     TTL cache
//	jobs.go      background job queue and interval scheduler
//	events.go    wildcard event bus
//	i18n.go      localization
//	rbac.go      role based access control and API key auth
//	totp.go      RFC 6238 TOTP
//	export.go    CSV (formula-injection guard) and NDJSON export
//	env.go       .env loader
//	db.go        pluggable database interface and in-memory JSON store
//	static.go     static file serving with traversal guard
//	testing.go    in-process test client
//	webhooks.go   HMAC-SHA256 signed webhooks with SSRF guard
//	ai.go         zero-SDK OpenAI-compatible AI client
//	live.go       thread-safe SSE realtime hub
//	ws.go         native RFC 6455 WebSocket handshake and frame codec
//	telemetry.go  Prometheus metrics middleware and renderer
//	resilience.go thread-safe circuit breaker
package djonggo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// HandlerFunc handles an HTTP route.
type HandlerFunc func(*Context)

// Middleware wraps the next handler in an onion-style pipeline. A middleware
// short-circuits the request by returning without calling next.
type Middleware func(c *Context, next func())

// ActionHandler handles a Zero-API RPC call. The input is the decoded JSON
// object (or the schema-parsed value for schema actions).
type ActionHandler func(input map[string]any, c *Context) (any, error)

// statusWriter wraps an http.ResponseWriter to remember the status code and
// whether a response has been started.
type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

// WriteHeader records the first status code and forwards it.
func (w *statusWriter) WriteHeader(code int) {
	if w.wrote {
		return
	}
	w.status = code
	w.wrote = true
	w.ResponseWriter.WriteHeader(code)
}

// Write starts the response with 200 if needed and forwards the bytes.
func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

// Flush forwards to the underlying writer when it supports flushing (SSE).
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap exposes the underlying writer to http.ResponseController.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Context holds per-request parameters, the decoded body and response helpers.
type Context struct {
	// Request is the underlying HTTP request.
	Request *http.Request
	// Writer is the response writer (wrapped to track the status code).
	Writer http.ResponseWriter
	// Params holds route parameters such as :id and the "*" wildcard.
	Params map[string]string
	// Query holds the first value of every query string key.
	Query map[string]string
	// Body holds the decoded JSON object body (empty when absent).
	Body map[string]any
	// Status is the last status code written through the helpers.
	Status int
	// User is the authenticated principal set by Auth middleware or plugins.
	User map[string]any
	// App is the owning application.
	App *App

	sw     *statusWriter
	locals map[string]any
}

// JSON writes a JSON response with the given HTTP status code.
func (c *Context) JSON(status int, data any) {
	buf, err := json.Marshal(data)
	if err != nil {
		// Encoding failures must never produce a partial body.
		status = http.StatusInternalServerError
		buf = []byte(`{"ok":false,"error":"Response encoding failed"}`)
	}
	c.Status = status
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.Writer.WriteHeader(status)
	_, _ = c.Writer.Write(append(buf, '\n'))
}

// Text writes a plain-text response.
func (c *Context) Text(status int, body string) {
	c.Status = status
	c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Writer.WriteHeader(status)
	_, _ = c.Writer.Write([]byte(body))
}

// HTML writes an HTML response. The caller is responsible for escaping.
func (c *Context) HTML(status int, body string) {
	c.Status = status
	c.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	c.Writer.WriteHeader(status)
	_, _ = c.Writer.Write([]byte(body))
}

// Redirect sends an HTTP redirect to the given location, rejecting CR, LF, or NUL characters.
func (c *Context) Redirect(status int, location string) {
	if strings.ContainsAny(location, "\r\n\x00") {
		c.JSON(http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid redirect location"})
		return
	}
	c.Status = status
	http.Redirect(c.Writer, c.Request, location, status)
}

// SetHeader sets a response header, ignoring names or values containing CR, LF, or NUL bytes.
func (c *Context) SetHeader(key, value string) {
	if key == "" || strings.ContainsAny(key, "\r\n\x00") || strings.ContainsAny(value, "\r\n\x00") {
		return
	}
	c.Writer.Header().Set(key, value)
}

// Header returns a request header value.
func (c *Context) Header(key string) string { return c.Request.Header.Get(key) }

// SetCookie adds a Set-Cookie header to the response.
func (c *Context) SetCookie(cookie *http.Cookie) { http.SetCookie(c.Writer, cookie) }

// Set stores a request-scoped value that later middleware can read.
func (c *Context) Set(key string, value any) {
	if c.locals == nil {
		c.locals = make(map[string]any)
	}
	c.locals[key] = value
}

// Get reads a request-scoped value stored with Set.
func (c *Context) Get(key string) (any, bool) {
	v, ok := c.locals[key]
	return v, ok
}

// Sent reports whether a response has already been started.
func (c *Context) Sent() bool { return c.sw != nil && c.sw.wrote }

// StatusCode returns the status code written so far (200 when nothing was sent).
func (c *Context) StatusCode() int {
	if c.sw != nil && c.sw.wrote {
		return c.sw.status
	}
	return http.StatusOK
}

// Validate parses the JSON body against a schema and returns the cleaned object.
func (c *Context) Validate(schema Schema) (map[string]any, error) {
	val, issues := schema.Parse(c.Body, "body")
	if len(issues) > 0 {
		return nil, &ValidationError{Issues: issues}
	}
	obj, _ := val.(map[string]any)
	if obj == nil {
		obj = map[string]any{}
	}
	return obj, nil
}

// routeEntry is one registered HTTP route.
type routeEntry struct {
	method   string
	pattern  string
	segments []string
	handler  HandlerFunc
	plugin   string
}

// mwEntry is one registered global middleware.
type mwEntry struct {
	fn      Middleware
	plugin  string
	enabled bool
}

// pluginEntry tracks an installed plugin.
type pluginEntry struct {
	name     string
	enabled  bool
	teardown func(*App)
}

// actionEntry is one registered RPC action.
type actionEntry struct {
	description string
	required    []string
	schema      Schema
	handler     ActionHandler
}

// RouteInfo describes a registered route for introspection.
type RouteInfo struct {
	Method  string `json:"method"`
	Pattern string `json:"pattern"`
	Plugin  string `json:"plugin,omitempty"`
}

// PluginInfo describes an installed plugin for introspection.
type PluginInfo struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

// App is the core DjongGO application implementing http.Handler.
type App struct {
	// Name is shown in health, MCP and log output.
	Name string
	// MaxBodyBytes caps request bodies (default 1 MiB).
	MaxBodyBytes int64
	// Auth signs and verifies session tokens.
	Auth *Auth
	// Cache is the shared TTL cache battery.
	Cache *Cache
	// Jobs is the background job queue battery.
	Jobs *Jobs
	// Events is the wildcard event bus battery.
	Events *Events
	// I18n is the localization battery.
	I18n *I18n
	// DB is the embedded in-memory JSON store (optionally file backed).
	DB *DjongDB
	// Live is the thread-safe Server-Sent Events realtime broadcast hub.
	Live *LiveHub
	// Telemetry collects HTTP metrics when EnableTelemetry is active.
	Telemetry *Telemetry
	// OnError, when set, observes recovered panics.
	OnError func(c *Context, err error)

	startedAt   time.Time
	routes      []routeEntry
	actions     map[string]actionEntry
	middlewares []mwEntry
	plugins     map[string]*pluginEntry
	adapters    map[string]DBAdapter
	server      *http.Server
	mu          sync.RWMutex
}

// New creates a new DjongGO App with baseline security headers enabled.
func New(name string) *App {
	if name == "" {
		name = "DjongGO App"
	}
	db, _ := NewDjongDB("") // an empty path never fails
	a := &App{
		Name:         name,
		MaxBodyBytes: 1 << 20, // 1 MiB default
		Auth:         NewAuth(""),
		Cache:        NewCache(CacheOptions{}),
		Jobs:         NewJobs(JobsOptions{}),
		Events:       NewEvents(),
		I18n:         NewI18n("en"),
		DB:           db,
		Live:         NewLiveHub(),
		Telemetry:    NewTelemetry(),
		startedAt:    time.Now(),
		actions:      make(map[string]actionEntry),
		plugins:      make(map[string]*pluginEntry),
		adapters:     make(map[string]DBAdapter),
	}
	a.Use(SecureHeaders())
	return a
}

// Use registers a global middleware.
func (a *App) Use(mw Middleware) *App {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.middlewares = append(a.middlewares, mwEntry{fn: mw, enabled: true})
	return a
}

// Plugin installs a named plugin. The setup function may register middleware,
// routes and actions and returns an optional teardown callback. Installing a
// plugin under an existing name replaces the old one.
func (a *App) Plugin(name string, setup func(*App) func(*App)) *App {
	a.Unplug(name)
	a.mu.RLock()
	mwBefore, rtBefore := len(a.middlewares), len(a.routes)
	a.mu.RUnlock()

	var teardown func(*App)
	if setup != nil {
		teardown = setup(a)
	}

	a.mu.Lock()
	// Tag everything the setup registered so toggling and unplugging can find it.
	for i := mwBefore; i < len(a.middlewares); i++ {
		a.middlewares[i].plugin = name
	}
	for i := rtBefore; i < len(a.routes); i++ {
		a.routes[i].plugin = name
	}
	a.plugins[name] = &pluginEntry{name: name, enabled: true, teardown: teardown}
	a.mu.Unlock()
	return a
}

// setPluginState flips the enabled flag of a plugin and its middleware.
func (a *App) setPluginState(name string, enabled bool) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	p, ok := a.plugins[name]
	if !ok {
		return false
	}
	p.enabled = enabled
	for i := range a.middlewares {
		if a.middlewares[i].plugin == name {
			a.middlewares[i].enabled = enabled
		}
	}
	return true
}

// DisablePlugin temporarily disables a plugin's middleware.
func (a *App) DisablePlugin(name string) bool { return a.setPluginState(name, false) }

// EnablePlugin re-enables a disabled plugin.
func (a *App) EnablePlugin(name string) bool { return a.setPluginState(name, true) }

// Unplug removes a plugin with its middleware and routes, then runs teardown.
func (a *App) Unplug(name string) bool {
	a.mu.Lock()
	p, ok := a.plugins[name]
	if !ok {
		a.mu.Unlock()
		return false
	}
	delete(a.plugins, name)
	// Build fresh slices so in-flight request snapshots stay valid.
	keptMw := make([]mwEntry, 0, len(a.middlewares))
	for _, m := range a.middlewares {
		if m.plugin != name {
			keptMw = append(keptMw, m)
		}
	}
	a.middlewares = keptMw
	keptRt := make([]routeEntry, 0, len(a.routes))
	for _, r := range a.routes {
		if r.plugin != name {
			keptRt = append(keptRt, r)
		}
	}
	a.routes = keptRt
	a.mu.Unlock()

	if p.teardown != nil {
		p.teardown(a)
	}
	return true
}

// ListPlugins returns the installed plugins sorted by name.
func (a *App) ListPlugins() []PluginInfo {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]PluginInfo, 0, len(a.plugins))
	for _, p := range a.plugins {
		out = append(out, PluginInfo{Name: p.name, Enabled: p.enabled})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// normalizePattern returns the canonical form of a route pattern and its segments.
func normalizePattern(pattern string) (string, []string) {
	trimmed := strings.Trim(pattern, "/")
	if trimmed == "" {
		return "/", nil
	}
	return "/" + trimmed, strings.Split(trimmed, "/")
}

// chain runs per-route middleware in front of a handler.
func chain(mws []Middleware, h HandlerFunc) HandlerFunc {
	if len(mws) == 0 {
		return h
	}
	return func(c *Context) {
		var run func(i int)
		run = func(i int) {
			if i < len(mws) {
				mws[i](c, func() { run(i + 1) })
				return
			}
			h(c)
		}
		run(0)
	}
}

// Handle registers an HTTP route supporting ":param" and "*" wildcard segments.
func (a *App) Handle(method, pattern string, handler HandlerFunc, mws ...Middleware) *App {
	norm, segs := normalizePattern(pattern)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.routes = append(a.routes, routeEntry{
		method:   strings.ToUpper(method),
		pattern:  norm,
		segments: segs,
		handler:  chain(mws, handler),
	})
	return a
}

// Get registers a GET route.
func (a *App) Get(pattern string, h HandlerFunc, mws ...Middleware) *App {
	return a.Handle(http.MethodGet, pattern, h, mws...)
}

// Post registers a POST route.
func (a *App) Post(pattern string, h HandlerFunc, mws ...Middleware) *App {
	return a.Handle(http.MethodPost, pattern, h, mws...)
}

// Put registers a PUT route.
func (a *App) Put(pattern string, h HandlerFunc, mws ...Middleware) *App {
	return a.Handle(http.MethodPut, pattern, h, mws...)
}

// Patch registers a PATCH route.
func (a *App) Patch(pattern string, h HandlerFunc, mws ...Middleware) *App {
	return a.Handle(http.MethodPatch, pattern, h, mws...)
}

// Delete registers a DELETE route.
func (a *App) Delete(pattern string, h HandlerFunc, mws ...Middleware) *App {
	return a.Handle(http.MethodDelete, pattern, h, mws...)
}

// Group registers routes under a shared prefix and middleware list.
type Group struct {
	app    *App
	prefix string
	mws    []Middleware
}

// Group creates a route group with a path prefix and optional middleware.
func (a *App) Group(prefix string, mws ...Middleware) *Group {
	return &Group{app: a, prefix: strings.TrimRight(prefix, "/"), mws: mws}
}

// Handle registers a route inside the group.
func (g *Group) Handle(method, pattern string, h HandlerFunc) *Group {
	g.app.Handle(method, g.prefix+"/"+strings.Trim(pattern, "/"), h, g.mws...)
	return g
}

// Get registers a GET route inside the group.
func (g *Group) Get(pattern string, h HandlerFunc) *Group {
	return g.Handle(http.MethodGet, pattern, h)
}

// Post registers a POST route inside the group.
func (g *Group) Post(pattern string, h HandlerFunc) *Group {
	return g.Handle(http.MethodPost, pattern, h)
}

// Put registers a PUT route inside the group.
func (g *Group) Put(pattern string, h HandlerFunc) *Group {
	return g.Handle(http.MethodPut, pattern, h)
}

// Delete registers a DELETE route inside the group.
func (g *Group) Delete(pattern string, h HandlerFunc) *Group {
	return g.Handle(http.MethodDelete, pattern, h)
}

// Routes returns every registered route in registration order.
func (a *App) Routes() []RouteInfo {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]RouteInfo, 0, len(a.routes))
	for _, r := range a.routes {
		out = append(out, RouteInfo{Method: r.method, Pattern: r.pattern, Plugin: r.plugin})
	}
	return out
}

// Action registers a Zero-API RPC endpoint at POST /__djong/rpc/<name>.
// The required list names top-level body fields that must be present.
func (a *App) Action(name, description string, required []string, h ActionHandler) *App {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.actions[name] = actionEntry{description: description, required: required, handler: h}
	return a
}

// ActionSchema registers an RPC action whose input is validated by a schema.
// The handler receives the cleaned object (unknown keys stripped, defaults applied).
func (a *App) ActionSchema(name, description string, schema Schema, h ActionHandler) *App {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.actions[name] = actionEntry{description: description, schema: schema, handler: h}
	return a
}

// actionNames returns the registered action names in sorted order.
func (a *App) actionNames() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	names := make([]string, 0, len(a.actions))
	for k := range a.actions {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// lookupAction fetches one action entry under the read lock.
func (a *App) lookupAction(name string) (actionEntry, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	e, ok := a.actions[name]
	return e, ok
}

// runAction validates input for an action and executes it.
func (a *App) runAction(act actionEntry, body map[string]any, c *Context) (any, error) {
	input := body
	if act.schema != nil {
		val, issues := act.schema.Parse(body, "input")
		if len(issues) > 0 {
			return nil, &ValidationError{Issues: issues}
		}
		if obj, ok := val.(map[string]any); ok {
			input = obj
		} else {
			input = map[string]any{}
		}
	} else {
		for _, field := range act.required {
			if _, present := body[field]; !present {
				return nil, errors.New("Missing required field: " + field)
			}
		}
	}
	return act.handler(input, c)
}

// Inspect returns a JSON-friendly snapshot of routes, actions and plugins.
func (a *App) Inspect() map[string]any {
	return map[string]any{
		"name":    a.Name,
		"routes":  a.Routes(),
		"actions": a.actionNames(),
		"plugins": a.ListPlugins(),
	}
}

// matchSegments matches request path parts against a route pattern.
func matchSegments(segs, parts []string) (map[string]string, bool) {
	params := make(map[string]string)
	for i, seg := range segs {
		if seg == "*" {
			// Every earlier segment matched, so i <= len(parts) holds here.
			params["*"] = strings.Join(parts[i:], "/")
			return params, true
		}
		if i >= len(parts) {
			return nil, false
		}
		if strings.HasPrefix(seg, ":") {
			params[seg[1:]] = parts[i]
		} else if seg != parts[i] {
			return nil, false
		}
	}
	return params, len(parts) == len(segs)
}

// ServeHTTP implements http.Handler for full portability.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
	ctx := &Context{
		Request: r,
		Writer:  sw,
		Params:  make(map[string]string),
		Query:   make(map[string]string),
		Body:    make(map[string]any),
		Status:  http.StatusOK,
		App:     a,
		sw:      sw,
	}
	for k, vals := range r.URL.Query() {
		if len(vals) > 0 {
			ctx.Query[k] = vals[0]
		}
	}

	// Convert handler panics into a 500 instead of killing the connection.
	defer func() {
		if rec := recover(); rec != nil {
			if a.OnError != nil {
				a.OnError(ctx, fmt.Errorf("panic: %v", rec))
			}
			if !ctx.Sent() {
				ctx.JSON(http.StatusInternalServerError, map[string]any{"ok": false, "error": "Internal server error"})
			}
		}
	}()

	if r.Body != nil {
		raw, err := io.ReadAll(io.LimitReader(r.Body, a.MaxBodyBytes+1))
		if err != nil {
			ctx.JSON(http.StatusBadRequest, map[string]any{"ok": false, "error": "Unreadable request body"})
			return
		}
		if int64(len(raw)) > a.MaxBodyBytes {
			ctx.JSON(http.StatusRequestEntityTooLarge, map[string]any{"ok": false, "error": "Payload too large"})
			return
		}
		if len(raw) > 0 && strings.Contains(r.Header.Get("Content-Type"), "application/json") {
			if err := json.Unmarshal(raw, &ctx.Body); err != nil || ctx.Body == nil {
				ctx.Body = make(map[string]any)
				ctx.JSON(http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid JSON body"})
				return
			}
		}
	}

	// Snapshot the enabled middleware so plugin toggles never race a request.
	a.mu.RLock()
	active := make([]Middleware, 0, len(a.middlewares))
	for _, m := range a.middlewares {
		if m.enabled {
			active = append(active, m.fn)
		}
	}
	a.mu.RUnlock()

	var dispatch func(int)
	dispatch = func(idx int) {
		if idx < len(active) {
			active[idx](ctx, func() { dispatch(idx + 1) })
			return
		}
		a.terminal(ctx)
	}
	dispatch(0)
}

// terminal is the innermost handler: built-in endpoints, RPC and routes.
func (a *App) terminal(ctx *Context) {
	r := ctx.Request

	if r.Method == http.MethodGet && r.URL.Path == "/__djong/health" {
		a.mu.RLock()
		routeCount := len(a.routes)
		a.mu.RUnlock()
		ctx.JSON(http.StatusOK, map[string]any{
			"ok":      true,
			"name":    a.Name,
			"uptime":  time.Since(a.startedAt).Seconds(),
			"routes":  routeCount,
			"actions": a.actionNames(),
		})
		return
	}

	if r.Method == http.MethodGet && r.URL.Path == "/__djong/client.js" {
		ctx.Status = http.StatusOK
		ctx.SetHeader("Content-Type", "application/javascript; charset=utf-8")
		ctx.Writer.WriteHeader(http.StatusOK)
		_, _ = ctx.Writer.Write([]byte(djongClientJS))
		return
	}

	if r.Method == http.MethodGet && r.URL.Path == "/__djong/live" {
		a.Live.ServeSSE(ctx)
		return
	}

	if r.Method == http.MethodGet && r.URL.Path == "/__djong/studio" {
		if strings.EqualFold(strings.TrimSpace(os.Getenv("DJONG_ENV")), "production") {
			ctx.JSON(http.StatusNotFound, map[string]any{"ok": false, "error": "Not found"})
			return
		}
		ctx.HTML(http.StatusOK, a.renderStudioHTML())
		return
	}

	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/__djong/rpc/") {
		name := strings.TrimPrefix(r.URL.Path, "/__djong/rpc/")
		act, ok := a.lookupAction(name)
		if !ok {
			ctx.JSON(http.StatusNotFound, map[string]any{"ok": false, "error": "Unknown action: " + name})
			return
		}
		res, err := a.runAction(act, ctx.Body, ctx)
		if err != nil {
			var verr *ValidationError
			if errors.As(err, &verr) {
				ctx.JSON(http.StatusBadRequest, map[string]any{"ok": false, "error": "Validation failed", "issues": verr.Issues})
				return
			}
			ctx.JSON(http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, map[string]any{"ok": true, "data": res})
		return
	}

	parts := []string{}
	if trimmed := strings.Trim(r.URL.Path, "/"); trimmed != "" {
		parts = strings.Split(trimmed, "/")
	}
	method := r.Method

	a.mu.RLock()
	routes := a.routes
	a.mu.RUnlock()

	for _, rt := range routes {
		if rt.method != method && rt.method != "ALL" && !(method == http.MethodHead && rt.method == http.MethodGet) {
			continue
		}
		if params, ok := matchSegments(rt.segments, parts); ok {
			ctx.Params = params
			rt.handler(ctx)
			return
		}
	}

	if !ctx.Sent() {
		ctx.JSON(http.StatusNotFound, map[string]any{"ok": false, "error": "Not found"})
	}
}

// Listen starts the HTTP server, selecting the next free port when busy, and
// blocks until the server stops. A graceful Shutdown returns nil.
func (a *App) Listen(host string, port int) error {
	var ln net.Listener
	var err error
	chosen := port
	for p := port; p < port+100; p++ {
		ln, err = net.Listen("tcp", fmt.Sprintf("%s:%d", host, p))
		if err == nil {
			chosen = p
			break
		}
	}
	if err != nil {
		return err
	}
	fmt.Printf("[DjongGO] %s listening on http://%s:%d\n", a.Name, host, chosen)
	return a.Serve(ln)
}

// Serve runs the app on an existing listener with safe server timeouts.
func (a *App) Serve(ln net.Listener) error {
	srv := &http.Server{
		Handler:           a,
		ReadHeaderTimeout: 10 * time.Second, // mitigates slowloris
		IdleTimeout:       120 * time.Second,
	}
	a.mu.Lock()
	a.server = srv
	a.mu.Unlock()
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Shutdown gracefully stops the HTTP server and the job scheduler.
func (a *App) Shutdown(ctx context.Context) error {
	a.Jobs.StopAll()
	a.mu.RLock()
	srv := a.server
	a.mu.RUnlock()
	if srv == nil {
		return nil
	}
	return srv.Shutdown(ctx)
}

const djongClientJS = `(function (root) {
  let activeEffect = null;

  function signal(initial) {
    let value = initial;
    const subs = new Set();
    function read() {
      if (activeEffect) subs.add(activeEffect);
      return value;
    }
    read.set = function (next) {
      value = typeof next === "function" ? next(value) : next;
      subs.forEach(function (fn) { fn(); });
    };
    read.peek = function () {
      return value;
    };
    return read;
  }

  function effect(fn) {
    function run() {
      const prev = activeEffect;
      activeEffect = run;
      try {
        fn();
      } finally {
        activeEffect = prev;
      }
    }
    run();
    return run;
  }

  function computed(fn) {
    const out = signal(undefined);
    effect(function () {
      out.set(fn());
    });
    return function () {
      return out();
    };
  }

  async function call(action, input) {
    const res = await fetch("/__djong/rpc/" + encodeURIComponent(action), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input || {})
    });
    const json = await res.json();
    if (!res.ok || !json.ok) {
      throw new Error((json && json.error) || "RPC call failed");
    }
    return json.data;
  }

  const api = { signal: signal, computed: computed, effect: effect, call: call };
  if (typeof root !== "undefined") {
    root.Djong = api;
  }
})(typeof window !== "undefined" ? window : globalThis);
`

// renderStudioHTML renders the built-in DjongGO Studio inspection HTML page.
func (a *App) renderStudioHTML() string {
	routes := a.Routes()
	actionNames := a.actionNames()
	plugins := a.ListPlugins()
	uptime := time.Since(a.startedAt).Round(time.Millisecond).String()

	var routeRows strings.Builder
	if len(routes) == 0 {
		routeRows.WriteString(`<tr><td colspan="3" class="muted">No routes registered</td></tr>`)
	} else {
		for _, rt := range routes {
			plug := rt.Plugin
			if plug == "" {
				plug = "-"
			}
			routeRows.WriteString(fmt.Sprintf(
				`<tr><td><span class="badge">%s</span></td><td><code>%s</code></td><td>%s</td></tr>`,
				html.EscapeString(rt.Method),
				html.EscapeString(rt.Pattern),
				html.EscapeString(plug),
			))
		}
	}

	var actionRows strings.Builder
	if len(actionNames) == 0 {
		actionRows.WriteString(`<tr><td colspan="2" class="muted">No RPC actions registered</td></tr>`)
	} else {
		for _, name := range actionNames {
			act, _ := a.lookupAction(name)
			desc := act.description
			if desc == "" {
				desc = "-"
			}
			actionRows.WriteString(fmt.Sprintf(
				`<tr><td><code>%s</code></td><td>%s</td></tr>`,
				html.EscapeString(name),
				html.EscapeString(desc),
			))
		}
	}

	var pluginRows strings.Builder
	if len(plugins) == 0 {
		pluginRows.WriteString(`<tr><td colspan="2" class="muted">No plugins installed</td></tr>`)
	} else {
		for _, p := range plugins {
			state := "disabled"
			cls := "badge-off"
			if p.Enabled {
				state = "enabled"
				cls = "badge-on"
			}
			pluginRows.WriteString(fmt.Sprintf(
				`<tr><td><code>%s</code></td><td><span class="%s">%s</span></td></tr>`,
				html.EscapeString(p.Name),
				cls,
				state,
			))
		}
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>DjongGO Studio - %s</title>
  <style>
    :root { --bg: #0b1120; --panel: #111827; --border: #1f2937; --text: #e5e7eb; --muted: #9ca3af; --accent: #38bdf8; --ok: #22c55e; --off: #ef4444; }
    * { box-sizing: border-box; }
    body { margin: 0; font-family: system-ui, -apple-system, Segoe UI, Roboto, sans-serif; background: var(--bg); color: var(--text); padding: 28px; }
    .wrap { max-width: 1080px; margin: 0 auto; }
    header { display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--border); padding-bottom: 16px; margin-bottom: 24px; }
    h1 { margin: 0; font-size: 22px; color: #f8fafc; }
    h2 { margin: 0 0 12px 0; font-size: 16px; color: #f8fafc; }
    .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 14px; margin-bottom: 24px; }
    .card { background: var(--panel); border: 1px solid var(--border); border-radius: 10px; padding: 16px; margin-bottom: 18px; }
    .stat-label { font-size: 12px; text-transform: uppercase; letter-spacing: 0.05em; color: var(--muted); }
    .stat-val { font-size: 22px; font-weight: 700; margin-top: 6px; color: var(--accent); }
    table { width: 100%%; border-collapse: collapse; font-size: 14px; }
    th, td { text-align: left; padding: 9px 10px; border-bottom: 1px solid var(--border); }
    th { color: var(--muted); font-weight: 600; font-size: 12px; text-transform: uppercase; }
    code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; color: #bae6fd; }
    .badge { display: inline-block; padding: 2px 8px; border-radius: 4px; background: #1e293b; color: var(--accent); font-size: 12px; font-weight: 600; }
    .badge-on { display: inline-block; padding: 2px 8px; border-radius: 4px; background: #052e16; color: var(--ok); font-size: 12px; font-weight: 600; }
    .badge-off { display: inline-block; padding: 2px 8px; border-radius: 4px; background: #450a0a; color: var(--off); font-size: 12px; font-weight: 600; }
    .muted { color: var(--muted); }
  </style>
</head>
<body>
  <div class="wrap">
    <header>
      <h1>DjongGO Studio &mdash; %s</h1>
      <span class="badge-on">HEALTHY</span>
    </header>
    <section class="stats">
      <div class="card"><div class="stat-label">Uptime</div><div class="stat-val">%s</div></div>
      <div class="card"><div class="stat-label">HTTP Routes</div><div class="stat-val">%d</div></div>
      <div class="card"><div class="stat-label">RPC Actions</div><div class="stat-val">%d</div></div>
      <div class="card"><div class="stat-label">Plugins</div><div class="stat-val">%d</div></div>
    </section>
    <section class="card">
      <h2>HTTP Routes</h2>
      <table><thead><tr><th>Method</th><th>Pattern</th><th>Plugin</th></tr></thead><tbody>%s</tbody></table>
    </section>
    <section class="card">
      <h2>Zero-API RPC Actions</h2>
      <table><thead><tr><th>Action</th><th>Description</th></tr></thead><tbody>%s</tbody></table>
    </section>
    <section class="card">
      <h2>Installed Plugins</h2>
      <table><thead><tr><th>Plugin</th><th>Status</th></tr></thead><tbody>%s</tbody></table>
    </section>
  </div>
</body>
</html>
`, html.EscapeString(a.Name), html.EscapeString(a.Name), html.EscapeString(uptime), len(routes), len(actionNames), len(plugins), routeRows.String(), actionRows.String(), pluginRows.String())
}
