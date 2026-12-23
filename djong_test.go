package djonggo

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRoutingGroupsRPCMCPAndPlugins(t *testing.T) {
	app := New("Test Go App")
	app.EnableMCP()

	app.Get("/users/:id", func(c *Context) {
		c.JSON(http.StatusOK, map[string]any{"id": c.Params["id"], "role": c.Query["role"]})
	})

	api := app.Group("/api/v1")
	api.Get("/files/*", func(c *Context) {
		c.Text(http.StatusOK, c.Params["*"])
	})

	app.Action("math.add", "Add two numbers", []string{"a", "b"}, func(in map[string]any, _ *Context) (any, error) {
		a, _ := in["a"].(float64)
		b, _ := in["b"].(float64)
		return map[string]any{"sum": a + b}, nil
	})

	app.ActionSchema("user.create", "Create user", S.Object(map[string]Schema{
		"email": S.String().Email().Trim(),
		"role":  S.Enum("admin", "member").Default("member"),
	}), func(in map[string]any, _ *Context) (any, error) {
		return in, nil
	})

	tc := NewTestClient(app)

	// 1. Dynamic route + security header
	res := tc.Get("/users/42?role=admin")
	if res.Status != http.StatusOK || res.Headers.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("unexpected route response: %d", res.Status)
	}

	// 2. Group wildcard route
	resWild := tc.Get("/api/v1/files/docs/readme.md")
	if resWild.Status != http.StatusOK || resWild.Text() != "docs/readme.md" {
		t.Fatalf("unexpected wildcard response: %d %q", resWild.Status, resWild.Text())
	}

	// 3. RPC action valid & invalid
	resRPC := tc.RPC("math.add", map[string]any{"a": 10, "b": 5})
	if resRPC.Status != http.StatusOK {
		t.Fatalf("expected 200, got %d", resRPC.Status)
	}
	var rpcResp map[string]any
	_ = resRPC.JSON(&rpcResp)
	if rpcResp["ok"] != true {
		t.Fatalf("expected ok=true")
	}

	resBad := tc.RPC("math.add", map[string]any{"a": 10})
	if resBad.Status != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing required field, got %d", resBad.Status)
	}

	// 4. Schema-validated RPC strips unknown keys and applies defaults
	resSchema := tc.RPC("user.create", map[string]any{"email": " dev@example.com ", "extra": "strip-me"})
	if resSchema.Status != http.StatusOK {
		t.Fatalf("expected 200 for schema action, got %d: %s", resSchema.Status, resSchema.Text())
	}
	var schemaResp map[string]any
	_ = resSchema.JSON(&schemaResp)
	data := schemaResp["data"].(map[string]any)
	if data["email"] != "dev@example.com" || data["role"] != "member" {
		t.Fatalf("unexpected cleaned schema output: %#v", data)
	}
	if _, exists := data["extra"]; exists {
		t.Fatalf("expected unknown key to be stripped")
	}

	// 5. MCP initialize, tools/list, tools/call, and llms.txt
	resLLMs := tc.Get("/__djong/llms.txt")
	if resLLMs.Status != http.StatusOK || !strings.Contains(resLLMs.Text(), "math.add") {
		t.Fatalf("unexpected llms.txt response: %d", resLLMs.Status)
	}
	resInit := tc.PostJSON("/__djong/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if resInit.Status != http.StatusOK {
		t.Fatalf("expected 200 for MCP initialize, got %d", resInit.Status)
	}
	resList := tc.PostJSON("/__djong/mcp", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	if resList.Status != http.StatusOK || !strings.Contains(resList.Text(), "user.create") {
		t.Fatalf("unexpected MCP tools/list: %d %s", resList.Status, resList.Text())
	}
	resCall := tc.PostJSON("/__djong/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params":  map[string]any{"name": "math.add", "arguments": map[string]any{"a": 2, "b": 3}},
	})
	if resCall.Status != http.StatusOK || !strings.Contains(resCall.Text(), `"sum":5`) {
		t.Fatalf("unexpected MCP tools/call: %d %s", resCall.Status, resCall.Text())
	}

	// 6. Plugin toggle, unplug, and Inspect
	tornDown := 0
	app.Plugin("custom:tag", func(a *App) func(*App) {
		a.Use(func(c *Context, next func()) {
			c.SetHeader("X-Tag", "on")
			next()
		})
		return func(*App) { tornDown++ }
	})
	if tc.Get("/__djong/health").Headers.Get("X-Tag") != "on" {
		t.Fatalf("expected X-Tag=on")
	}
	app.DisablePlugin("custom:tag")
	if tc.Get("/__djong/health").Headers.Get("X-Tag") != "" {
		t.Fatalf("expected X-Tag disabled")
	}
	app.EnablePlugin("custom:tag")
	if tc.Get("/__djong/health").Headers.Get("X-Tag") != "on" {
		t.Fatalf("expected X-Tag re-enabled")
	}
	app.Unplug("custom:tag")
	if tornDown != 1 {
		t.Fatalf("expected teardown count 1, got %d", tornDown)
	}
	snap := app.Inspect()
	if snap["name"] != "Test Go App" {
		t.Fatalf("unexpected inspect snapshot: %#v", snap)
	}
}

func TestSchemaValidatorAndJSONSchema(t *testing.T) {
	schema := S.Object(map[string]Schema{
		"name":   S.String().Min(2).Max(20),
		"age":    S.Int().Min(18),
		"active": S.Bool().Default(true),
		"tags":   S.Array(S.String().Min(1)).Min(1),
	})

	val, issues := schema.Parse(map[string]any{
		"name": "Budi",
		"age":  float64(25),
		"tags": []any{"go", "web"},
	}, "body")
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %#v", issues)
	}
	obj := val.(map[string]any)
	if obj["age"] != 25 || obj["active"] != true {
		t.Fatalf("unexpected parsed object: %#v", obj)
	}

	_, badIssues := schema.Parse(map[string]any{"name": "A", "age": 12.5, "tags": []any{}}, "body")
	if len(badIssues) < 3 {
		t.Fatalf("expected multiple validation issues, got %#v", badIssues)
	}

	js := schema.ToJSONSchema()
	if js["type"] != "object" {
		t.Fatalf("expected JSON schema type=object, got %#v", js)
	}
}

func TestAuthPBKDF2AndTOTP(t *testing.T) {
	auth := NewAuth("test-secret-key-for-unit-tests")

	tok, err := auth.SignToken(map[string]any{"sub": "u1", "role": "admin"}, time.Minute)
	if err != nil {
		t.Fatalf("SignToken failed: %v", err)
	}
	claims, err := auth.VerifyToken(tok)
	if err != nil || claims["sub"] != "u1" {
		t.Fatalf("VerifyToken failed: %v", err)
	}

	hash, err := auth.HashPassword("hunter2!")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if !auth.VerifyPassword("hunter2!", hash) {
		t.Fatalf("expected password verification to succeed")
	}
	if auth.VerifyPassword("wrong", hash) {
		t.Fatalf("expected wrong password to fail")
	}

	secret := GenerateTOTPSecret()
	now := time.Unix(1700000000, 0)
	code, err := GenerateTOTP(secret, now)
	if err != nil || len(code) != 6 {
		t.Fatalf("GenerateTOTP failed: %v %q", err, code)
	}
	if !VerifyTOTP(secret, code, now, 1) {
		t.Fatalf("VerifyTOTP should accept current code")
	}
	if !VerifyTOTP(secret, code, now.Add(30*time.Second), 1) {
		t.Fatalf("VerifyTOTP should accept adjacent window code")
	}
	if VerifyTOTP(secret, "000000", now, 0) && code != "000000" {
		t.Fatalf("VerifyTOTP should reject invalid code")
	}
	uri := TOTPURI("DjongGO", "dev@example.com", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/") {
		t.Fatalf("unexpected TOTP URI: %s", uri)
	}
}

func TestSecurityMiddlewaresAndUseDefaults(t *testing.T) {
	var logBuf bytes.Buffer
	app := New("SecApp").UseDefaults(DefaultsOptions{
		LoggerWriter: &logBuf,
		Cors:         &CorsOptions{AllowedOrigins: []string{"https://app.example.com"}},
		RateLimit:    &RateLimitOptions{Max: 2, Window: time.Minute},
		Csrf:         &CsrfOptions{},
		EnableMCP:    true,
	})
	app.Get("/ping", func(c *Context) { c.Text(http.StatusOK, "pong") })
	app.Post("/mutate", func(c *Context) { c.JSON(http.StatusOK, map[string]any{"ok": true}) })

	tc := NewTestClient(app)

	// GET sets CSRF cookie and CORS header
	r1 := tc.Get("/ping", map[string]string{"Origin": "https://app.example.com"})
	if r1.Status != http.StatusOK || r1.Headers.Get("Access-Control-Allow-Origin") != "https://app.example.com" {
		t.Fatalf("unexpected GET response: %d", r1.Status)
	}
	if !strings.Contains(logBuf.String(), "GET /ping 200") {
		t.Fatalf("expected logger output, got %q", logBuf.String())
	}

	// POST without CSRF token -> 403
	r2 := tc.PostJSON("/mutate", map[string]any{"x": 1})
	if r2.Status != http.StatusForbidden {
		t.Fatalf("expected 403 for missing CSRF token, got %d", r2.Status)
	}

	// 3rd request hits RateLimit -> 429
	r3 := tc.Get("/ping")
	if r3.Status != http.StatusTooManyRequests {
		t.Fatalf("expected 429 for rate limit, got %d", r3.Status)
	}

	// Verify UseDefaults registered named plugins
	plugins := app.ListPlugins()
	if len(plugins) < 5 {
		t.Fatalf("expected >=5 default plugins, got %d", len(plugins))
	}
}

func TestServeStaticAndTraversalGuard(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hi static"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := New("StaticApp")
	app.Use(ServeStatic("/static", dir))
	tc := NewTestClient(app)

	okRes := tc.Get("/static/hello.txt")
	if okRes.Status != http.StatusOK || okRes.Text() != "hi static" {
		t.Fatalf("expected static file, got %d %q", okRes.Status, okRes.Text())
	}

	badRes := tc.Get("/static/../secret.txt")
	if badRes.Status != http.StatusForbidden {
		t.Fatalf("expected 403 on path traversal, got %d", badRes.Status)
	}
}

func TestBatteriesCacheJobsEventsI18nRBACDBEnvExport(t *testing.T) {
	// Cache
	cache := NewCache(CacheOptions{DefaultTTL: time.Minute, MaxEntries: 2})
	cache.Set("k1", "v1", 10*time.Millisecond)
	if v, ok := cache.Get("k1"); !ok || v != "v1" {
		t.Fatalf("cache miss for k1")
	}
	v2, err := cache.GetOrSet("k2", time.Minute, func() (any, error) { return 99, nil })
	if err != nil || v2 != 99 {
		t.Fatalf("GetOrSet failed: %v %v", v2, err)
	}
	time.Sleep(15 * time.Millisecond)
	if cache.Has("k1") {
		t.Fatalf("expected k1 to expire")
	}

	// Jobs: priority + retry + DLQ
	jobs := NewJobs(JobsOptions{MaxRetries: 2})
	var order []string
	jobs.Register("work", func(p map[string]any) error {
		order = append(order, p["id"].(string))
		return nil
	})
	jobs.Register("fail", func(_ map[string]any) error {
		return errors.New("boom")
	})
	jobs.Enqueue("work", map[string]any{"id": "low"}, EnqueueOptions{Priority: 1})
	jobs.Enqueue("work", map[string]any{"id": "high"}, EnqueueOptions{Priority: 10})
	jobs.Enqueue("fail", map[string]any{}, EnqueueOptions{MaxRetries: 2})
	jobs.Drain()
	if len(order) != 2 || order[0] != "high" || order[1] != "low" {
		t.Fatalf("unexpected job priority order: %#v", order)
	}
	if len(jobs.DeadLetters()) != 1 || jobs.Stats().DeadLetter != 1 {
		t.Fatalf("expected 1 dead-letter job, got %#v", jobs.Stats())
	}
	jobs.StopAll()

	// Events wildcard
	ev := NewEvents()
	hits := 0
	unsub := ev.On("user.*", func(_ string, _ any) { hits++ })
	ev.Once("*.created", func(_ string, _ any) { hits++ })
	ev.Emit("user.created", nil)
	ev.Emit("user.updated", nil)
	unsub()
	ev.Emit("user.deleted", nil)
	if hits != 3 {
		t.Fatalf("expected 3 event hits, got %d", hits)
	}

	// I18n
	i18n := NewI18n("en").
		Add("en", map[string]string{"hello": "Hello {{name}}"}).
		Add("id", map[string]string{"hello": "Halo {{name}}"})
	if got := i18n.T("id", "hello", map[string]any{"name": "Sari"}); got != "Halo Sari" {
		t.Fatalf("unexpected i18n translation: %q", got)
	}
	req := httptest.NewRequest(http.MethodGet, "/?lang=id", nil)
	if i18n.LocaleFromRequest(req) != "id" {
		t.Fatalf("expected locale id from query")
	}

	// RBAC + APIKeyAuth
	rbac := NewRBAC().DefineRole("editor", "posts:*")
	if !rbac.Can("editor", "posts:write") || rbac.Can("editor", "users:delete") {
		t.Fatalf("unexpected RBAC permission check")
	}
	app := New("RBACApp")
	app.Get("/posts", func(c *Context) {
		c.JSON(http.StatusOK, map[string]any{"sub": c.User["sub"]})
	}, APIKeyAuth(map[string]map[string]any{
		"key-123": {"sub": "bot", "role": "editor"},
	}, ""), rbac.RequirePermission("posts:read"))

	tc := NewTestClient(app)
	if tc.Get("/posts").Status != http.StatusUnauthorized {
		t.Fatalf("expected 401 without API key")
	}
	if tc.Get("/posts", map[string]string{"X-API-Key": "key-123"}).Status != http.StatusOK {
		t.Fatalf("expected 200 with valid API key and RBAC permission")
	}

	// DjongDB + DBAdapter
	dbPath := filepath.Join(t.TempDir(), "store.json")
	db, err := NewDjongDB(dbPath)
	if err != nil {
		t.Fatalf("NewDjongDB failed: %v", err)
	}
	app.RegisterDB("local", db)
	if ad, ok := app.GetDB("local"); !ok || ad.Ping(context.Background()) != nil {
		t.Fatalf("expected registered DBAdapter")
	}
	rec, err := db.Insert("items", map[string]any{"name": "Book"})
	if err != nil {
		t.Fatalf("Insert failed: %v", err)
	}
	id := rec["id"].(string)
	updated, ok, err := db.Update("items", id, map[string]any{"name": "Book v2"})
	if err != nil || !ok || updated["name"] != "Book v2" {
		t.Fatalf("Update failed: %v %v %#v", ok, err, updated)
	}
	deleted, err := db.Delete("items", id)
	if err != nil || !deleted || db.Count("items") != 0 {
		t.Fatalf("Delete failed: %v %v", deleted, err)
	}

	// Env
	parsed := ParseEnv("# comment\nexport FOO=\"bar\"\nNUM=42\n")
	if parsed["FOO"] != "bar" || parsed["NUM"] != "42" {
		t.Fatalf("unexpected ParseEnv output: %#v", parsed)
	}

	// Export CSV formula guard + NDJSON
	csvOut := ToCSV([]string{"name", "formula"}, []map[string]any{
		{"name": "Alice", "formula": "=CMD|' /C calc'!A0"},
	})
	if !strings.Contains(csvOut, "'=CMD") {
		t.Fatalf("expected CSV formula injection guard, got %q", csvOut)
	}
	ndjsonOut, err := ToNDJSON([]map[string]any{{"a": 1}, {"a": 2}})
	if err != nil || len(strings.Split(strings.TrimSpace(ndjsonOut), "\n")) != 2 {
		t.Fatalf("unexpected NDJSON output: %v %q", err, ndjsonOut)
	}
}

func TestEnterpriseSecurityFeatures(t *testing.T) {
	// 1. SSRF Guard
	if !IsSafeExternalURL("https://api.example.com/webhooks") {
		t.Fatalf("expected public https URL to be allowed")
	}
	if !IsSafeExternalURL("http://93.184.216.34/hook") {
		t.Fatalf("expected public IPv4 URL to be allowed")
	}
	blockedURLs := []string{
		"ftp://example.com/file",
		"file:///etc/passwd",
		"http://localhost/admin",
		"http://service.local/internal",
		"http://127.0.0.1:8080/secret",
		"http://10.0.0.1/internal",
		"http://172.16.0.5/internal",
		"http://192.168.1.1/router",
		"http://169.254.169.254/latest/meta-data/",
		"http://0.0.0.0/",
		"http://224.0.0.1/",
		"http://[::1]/",
		"http://[::ffff:127.0.0.1]/",
	}
	for _, u := range blockedURLs {
		if IsSafeExternalURL(u) {
			t.Fatalf("expected SSRF guard to block %q", u)
		}
	}

	// 2. CSP + Nonce + HSTS
	app := New("CSPApp")
	app.Use(SecureHeadersWith(SecurityHeadersOptions{
		CSP:            "default-src 'self'",
		EnableCSPNonce: true,
		HSTS:           "max-age=31536000; includeSubDomains",
	}))
	app.Get("/csp", func(c *Context) {
		nonce, _ := c.Get("csp_nonce")
		c.JSON(http.StatusOK, map[string]any{"nonce": nonce})
	})
	tc := NewTestClient(app)
	r1 := tc.Get("/csp")
	r2 := tc.Get("/csp")
	csp1 := r1.Headers.Get("Content-Security-Policy")
	csp2 := r2.Headers.Get("Content-Security-Policy")
	if !strings.Contains(csp1, "'nonce-") || csp1 == csp2 {
		t.Fatalf("expected unique CSP nonces per request, got %q and %q", csp1, csp2)
	}
	if r1.Headers.Get("Strict-Transport-Security") != "max-age=31536000; includeSubDomains" {
		t.Fatalf("expected HSTS header, got %q", r1.Headers.Get("Strict-Transport-Security"))
	}

	// 3. Token Revocation (jti) + Brute-Force Lockout
	auth := NewAuth("enterprise-sec-secret")
	tok, err := auth.SignToken(map[string]any{"sub": "u42"}, time.Minute)
	if err != nil {
		t.Fatalf("SignToken failed: %v", err)
	}
	claims, err := auth.VerifyToken(tok)
	if err != nil {
		t.Fatalf("VerifyToken failed: %v", err)
	}
	jti, ok := claims["jti"].(string)
	if !ok || jti == "" {
		t.Fatalf("expected jti claim in token, got %#v", claims)
	}
	if auth.IsRevoked(jti) {
		t.Fatalf("expected fresh token not to be revoked")
	}
	auth.RevokeToken(tok)
	if !auth.IsRevoked(jti) {
		t.Fatalf("expected revoked jti to be reported as revoked")
	}
	if _, err := auth.VerifyToken(tok); err == nil {
		t.Fatalf("expected VerifyToken to reject revoked token")
	}

	auth.ConfigureLockout(3, time.Minute)
	if auth.RecordFailedLogin("alice@example.com") {
		t.Fatalf("attempt 1 should not lock out")
	}
	if auth.RecordFailedLogin("alice@example.com") {
		t.Fatalf("attempt 2 should not lock out")
	}
	if !auth.RecordFailedLogin("alice@example.com") {
		t.Fatalf("attempt 3 should trigger lockout")
	}
	if !auth.IsLockedOut("alice@example.com") {
		t.Fatalf("expected alice@example.com to be locked out")
	}
	auth.ResetLoginAttempts("alice@example.com")
	if auth.IsLockedOut("alice@example.com") {
		t.Fatalf("expected lockout to clear after reset")
	}

	// 4. Secret Redaction
	raw := map[string]any{
		"user":     "alice",
		"password": "s3cr3t",
		"nested": map[string]any{
			"api_key":       "k-123",
			"Authorization": "Bearer xyz",
			"safe":          "visible",
		},
		"items": []any{
			map[string]any{"token": "tok-1", "x-api-key": "xk-1", "id": 1},
		},
		"headers": map[string]string{
			"Cookie":     "sid=abc",
			"Set-Cookie": "sid=def",
			"Accept":     "application/json",
		},
	}
	redacted := RedactSecrets(raw)
	if redacted["password"] != "[REDACTED]" || redacted["user"] != "alice" {
		t.Fatalf("unexpected top-level redaction: %#v", redacted)
	}
	if raw["password"] != "s3cr3t" {
		t.Fatalf("RedactSecrets must not mutate input map")
	}
	nested := redacted["nested"].(map[string]any)
	if nested["api_key"] != "[REDACTED]" || nested["Authorization"] != "[REDACTED]" || nested["safe"] != "visible" {
		t.Fatalf("unexpected nested redaction: %#v", nested)
	}
	item0 := redacted["items"].([]any)[0].(map[string]any)
	if item0["token"] != "[REDACTED]" || item0["x-api-key"] != "[REDACTED]" || item0["id"] != 1 {
		t.Fatalf("unexpected slice redaction: %#v", item0)
	}
	hdrs := redacted["headers"].(map[string]string)
	if hdrs["Cookie"] != "[REDACTED]" || hdrs["Set-Cookie"] != "[REDACTED]" || hdrs["Accept"] != "application/json" {
		t.Fatalf("unexpected header map redaction: %#v", hdrs)
	}

	// 5. Webhooks HMAC-SHA256 + SSRF enforcement
	wh := NewWebhooks("whsec_test_123")
	payload := []byte(`{"event":"invoice.paid"}`)
	nowTS := time.Now().Unix()
	sig := wh.Sign(payload, nowTS)
	if !wh.Verify(payload, sig, nowTS, 300) {
		t.Fatalf("expected valid webhook signature to verify")
	}
	if !wh.Verify(payload, "sha256="+sig, nowTS, 300) {
		t.Fatalf("expected sha256= prefixed signature to verify")
	}
	if wh.Verify([]byte(`{"event":"tampered"}`), sig, nowTS, 300) {
		t.Fatalf("expected tampered payload to fail verification")
	}
	if wh.Verify(payload, sig, nowTS-600, 300) {
		t.Fatalf("expected stale timestamp outside replay window to fail")
	}
	if _, err := wh.Send("http://169.254.169.254/latest/meta-data/", payload); err == nil {
		t.Fatalf("expected Send to block SSRF URL")
	}
}

func TestAdvancedParityBatteries(t *testing.T) {
	// 1. Reactive Signals Micro-Client (/__djong/client.js)
	app := New("Parity App")
	app.EnableTelemetry()
	app.Get("/ok", func(c *Context) {
		c.JSON(http.StatusOK, map[string]any{"ok": true})
	})
	app.Get("/boom", func(c *Context) {
		c.JSON(http.StatusInternalServerError, map[string]any{"ok": false})
	})
	app.Action("greet.hello", "Greet a user", []string{"name"}, func(in map[string]any, _ *Context) (any, error) {
		return map[string]any{"greeting": "hello"}, nil
	})
	app.Plugin("demo:audit", func(_ *App) func(*App) { return nil })

	tc := NewTestClient(app)

	clientRes := tc.Get("/__djong/client.js")
	if clientRes.Status != http.StatusOK {
		t.Fatalf("expected 200 for /__djong/client.js, got %d", clientRes.Status)
	}
	if ct := clientRes.Headers.Get("Content-Type"); !strings.Contains(ct, "application/javascript") {
		t.Fatalf("expected application/javascript content-type, got %q", ct)
	}
	js := clientRes.Text()
	for _, sym := range []string{"function signal", "function computed", "function effect", "async function call"} {
		if !strings.Contains(js, sym) {
			t.Fatalf("expected /__djong/client.js to contain %q", sym)
		}
	}

	// 2. Zero-SDK AI Client (SSRF guard + offline Transport)
	blockedAI := NewAIClient(AIClientOptions{
		APIKey:  "sk-test",
		BaseURL: "http://127.0.0.1:11434/v1",
	})
	if _, err := blockedAI.Chat([]AIMessage{{Role: "user", Content: "hi"}}); err == nil {
		t.Fatalf("expected AIClient to block private URL by default")
	}

	var capturedAuth string
	okAI := NewAIClient(AIClientOptions{
		APIKey:           "sk-test-key",
		BaseURL:          "http://127.0.0.1:11434/v1",
		Model:            "test-model",
		AllowPrivateURLs: true,
		Transport: func(req *http.Request) (*http.Response, error) {
			capturedAuth = req.Header.Get("Authorization")
			body := `{"model":"test-model","choices":[{"message":{"role":"assistant","content":"pong from ai"}}]}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		},
	})
	aiRes, err := okAI.Chat([]AIMessage{{Role: "user", Content: "ping"}})
	if err != nil {
		t.Fatalf("AIClient Chat failed: %v", err)
	}
	if capturedAuth != "Bearer sk-test-key" {
		t.Fatalf("expected Bearer auth header, got %q", capturedAuth)
	}
	if aiRes.Content != "pong from ai" || aiRes.Model != "test-model" {
		t.Fatalf("unexpected AI response: %#v", aiRes)
	}

	// 3. SSE Realtime (LiveHub + GET /__djong/live)
	frame := FormatSSE("update", map[string]any{"n": 1}, "evt-1")
	if !strings.Contains(frame, "id: evt-1\n") || !strings.Contains(frame, "event: update\n") || !strings.Contains(frame, `data: {"n":1}`) {
		t.Fatalf("unexpected SSE format: %q", frame)
	}
	subCh, unsub := app.Live.Subscribe()
	if delivered := app.Live.Publish("ping", "hello"); delivered != 1 {
		t.Fatalf("expected 1 delivered subscriber, got %d", delivered)
	}
	gotEv := <-subCh
	if gotEv.Event != "ping" || gotEv.Data != "hello" {
		t.Fatalf("unexpected LiveEvent: %#v", gotEv)
	}
	unsub()
	if app.Live.ClientCount() != 0 {
		t.Fatalf("expected 0 clients after unsub, got %d", app.Live.ClientCount())
	}

	sseCtx, cancelSSE := context.WithCancel(context.Background())
	sseReq := httptest.NewRequest(http.MethodGet, "/__djong/live", nil).WithContext(sseCtx)
	sseRec := httptest.NewRecorder()
	sseDone := make(chan struct{})
	go func() {
		defer close(sseDone)
		app.ServeHTTP(sseRec, sseReq)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for app.Live.ClientCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if app.Live.ClientCount() != 1 {
		cancelSSE()
		<-sseDone
		t.Fatalf("expected SSE client to register on /__djong/live")
	}
	app.Live.Publish("notice", map[string]any{"ok": true})
	time.Sleep(15 * time.Millisecond)
	cancelSSE()
	<-sseDone

	if ct := sseRec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("expected text/event-stream header, got %q", ct)
	}
	sseBody := sseRec.Body.String()
	if !strings.Contains(sseBody, ": connected") || !strings.Contains(sseBody, "event: notice") {
		t.Fatalf("unexpected SSE stream body: %q", sseBody)
	}

	// 4. WebSocket Native RFC 6455 (Accept key + frame encode/decode)
	if accept := ComputeWSAcceptKey("dGhlIHNhbXBsZSBub25jZQ=="); accept != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		t.Fatalf("RFC 6455 accept key mismatch: got %q", accept)
	}
	encoded := EncodeWSFrame([]byte("hello ws"), WSOpcodeText)
	op, decPayload, err := DecodeWSFrame(encoded)
	if err != nil || op != WSOpcodeText || string(decPayload) != "hello ws" {
		t.Fatalf("unmasked frame roundtrip failed: op=%d payload=%q err=%v", op, string(decPayload), err)
	}
	medium := bytes.Repeat([]byte("A"), 200)
	opMed, decMed, err := DecodeWSFrame(EncodeWSFrame(medium, WSOpcodeBinary))
	if err != nil || opMed != WSOpcodeBinary || !bytes.Equal(decMed, medium) {
		t.Fatalf("16-bit extended frame roundtrip failed: op=%d len=%d err=%v", opMed, len(decMed), err)
	}
	maskKey := []byte{0x37, 0xfa, 0x21, 0x3d}
	rawMsg := []byte("Hello")
	maskedFrame := []byte{0x81, 0x80 | byte(len(rawMsg))}
	maskedFrame = append(maskedFrame, maskKey...)
	for i, b := range rawMsg {
		maskedFrame = append(maskedFrame, b^maskKey[i%4])
	}
	opMask, decMask, err := DecodeWSFrame(maskedFrame)
	if err != nil || opMask != WSOpcodeText || string(decMask) != "Hello" {
		t.Fatalf("masked frame decode failed: op=%d payload=%q err=%v", opMask, string(decMask), err)
	}
	if _, _, err := DecodeWSFrame([]byte{0x81}); err == nil {
		t.Fatalf("expected error on truncated websocket frame")
	}

	// 5. Telemetry & Prometheus (/__djong/metrics)
	_ = tc.Get("/ok")
	_ = tc.Get("/boom")
	metricsRes := tc.Get("/__djong/metrics")
	if metricsRes.Status != http.StatusOK {
		t.Fatalf("expected 200 for /__djong/metrics, got %d", metricsRes.Status)
	}
	prom := metricsRes.Text()
	for _, needle := range []string{
		"djong_http_requests_total",
		"djong_http_errors_total 1",
		"djong_http_request_duration_seconds_sum",
		`djong_http_route_requests_total{method="GET",path="/ok",status="200"} 1`,
		`djong_http_route_requests_total{method="GET",path="/boom",status="500"} 1`,
	} {
		if !strings.Contains(prom, needle) {
			t.Fatalf("expected Prometheus output to contain %q, got:\n%s", needle, prom)
		}
	}

	// 6. Circuit Breaker (Closed -> Open -> HalfOpen -> Closed)
	cb := NewCircuitBreaker(CircuitBreakerOptions{
		FailureThreshold: 2,
		ResetTimeout:     25 * time.Millisecond,
		HalfOpenMaxCalls: 1,
	})
	if cb.State() != StateClosed {
		t.Fatalf("expected initial state closed, got %s", cb.State())
	}
	boomErr := errors.New("upstream down")
	_ = cb.Execute(func() error { return boomErr })
	_ = cb.Execute(func() error { return boomErr })
	if cb.State() != StateOpen {
		t.Fatalf("expected state open after threshold failures, got %s", cb.State())
	}
	called := false
	if err := cb.Execute(func() error { called = true; return nil }); !errors.Is(err, ErrCircuitOpen) || called {
		t.Fatalf("expected ErrCircuitOpen without calling fn, err=%v called=%v", err, called)
	}
	time.Sleep(35 * time.Millisecond)
	if cb.State() != StateHalfOpen {
		t.Fatalf("expected state half-open after reset timeout, got %s", cb.State())
	}
	if err := cb.Execute(func() error { return nil }); err != nil {
		t.Fatalf("expected probe execution to succeed, got %v", err)
	}
	if cb.State() != StateClosed {
		t.Fatalf("expected state closed after successful half-open probe, got %s", cb.State())
	}

	// 7. Visual Studio UI (/__djong/studio)
	t.Setenv("DJONG_ENV", "development")
	studioRes := tc.Get("/__djong/studio")
	if studioRes.Status != http.StatusOK {
		t.Fatalf("expected 200 for /__djong/studio in development, got %d", studioRes.Status)
	}
	studioHTML := studioRes.Text()
	for _, needle := range []string{"DjongGO Studio", "Parity App", "/ok", "greet.hello", "demo:audit"} {
		if !strings.Contains(studioHTML, needle) {
			t.Fatalf("expected studio HTML to contain %q", needle)
		}
	}

	t.Setenv("DJONG_ENV", "production")
	prodStudioRes := tc.Get("/__djong/studio")
	if prodStudioRes.Status != http.StatusNotFound {
		t.Fatalf("expected 404 for /__djong/studio in production, got %d", prodStudioRes.Status)
	}
}

func TestSecurityHardening(t *testing.T) {
	// 1. CRLF header injection guard in Context.SetHeader and Context.Redirect
	app := New("Hardened Go App")
	app.Get("/hdr", func(c *Context) {
		c.SetHeader("X-Safe", "ok")
		c.SetHeader("X-Evil", "bad\r\nSet-Cookie: hacked=1")
		c.Text(http.StatusOK, "ok")
	})
	app.Get("/redir", func(c *Context) {
		c.Redirect(http.StatusFound, "https://example.com/\r\nX-Injected: 1")
	})

	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "ok.txt"), []byte("hello"), 0o644)
	app.Use(ServeStatic("/static", dir))

	tc := NewTestClient(app)
	hdrRes := tc.Get("/hdr")
	if hdrRes.Status != http.StatusOK || hdrRes.Headers.Get("X-Safe") != "ok" || hdrRes.Headers.Get("X-Evil") != "" {
		t.Fatalf("expected CRLF header to be rejected, got headers=%v", hdrRes.Headers)
	}
	redirRes := tc.Get("/redir")
	if redirRes.Status != http.StatusBadRequest {
		t.Fatalf("expected 400 for CRLF redirect, got %d", redirRes.Status)
	}

	// 2. Backslash traversal blocked in ServeStatic
	bsReq := httptest.NewRequest(http.MethodGet, "/static/sub%5cfile.txt", nil)
	bsRec := httptest.NewRecorder()
	app.ServeHTTP(bsRec, bsReq)
	if bsRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for backslash static path, got %d", bsRec.Code)
	}

	// 3. Reserved IPv4 240.0.0.0/4 blocked by SSRF guard
	for _, u := range []string{"http://240.0.0.1/", "http://255.255.255.255/"} {
		if IsSafeExternalURL(u) {
			t.Fatalf("expected SSRF guard to block %s", u)
		}
	}
}
