**Languages:** **English** | [Bahasa Indonesia](./id/security-and-longevity.md)

# Security & Longevity

DjongGO is engineered for decades-long maintainability with zero supply-chain bloat and OWASP-aligned defaults.

## Built-In Security Controls

- **Baseline Security Headers**: `SecureHeaders()` is attached automatically in `djonggo.New(...)`, setting `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Content-Security-Policy`, and `Permissions-Policy`.
- **Request Body Limits**: `app.MaxBodyBytes` defaults to 1 MiB to prevent memory exhaustion.
- **Slowloris Mitigation**: `app.Serve` configures `ReadHeaderTimeout: 10s` and `IdleTimeout: 120s`.
- **HMAC-SHA256 Session Tokens**: `app.Auth.SignToken` and `app.Auth.VerifyToken` use `crypto/hmac` with constant-time signature comparison.
- **PBKDF2-SHA256 Password Hashing**: Pure stdlib RFC 2898 PBKDF2 with 100,000 iterations, random 16-byte salt, and `subtle.ConstantTimeCompare`.
- **RFC 6238 TOTP (2FA)**: `GenerateTOTPSecret`, `GenerateTOTP`, `VerifyTOTP`, and `TOTPURI` for authenticator apps.
- **CSRF Protection**: `CsrfProtection` enforces double-submit cookie/header verification on mutating requests.
- **Rate Limiting**: `RateLimit` caps requests per client IP with `X-RateLimit-*` response headers.
- **RBAC & API Keys**: `NewRBAC()` supports wildcard permissions (`*`, `posts:*`); `APIKeyAuth` verifies API keys in constant time.
- **Path Traversal Guard**: `ServeStatic` rejects `..`, null bytes, and paths escaping the configured root directory.
- **CSV Formula Injection Guard**: `ToCSV` neutralizes cells starting with `=`, `+`, `-`, `@`, `\t`, or `\r`.

## Zero-Dependency Longevity

Because DjongGO depends exclusively on the Go standard library (Go 1.22+), it inherits Go's compatibility promise: no transitive npm-style dependency tree, no broken third-party mirrors, and deterministic reproducible builds.

## Enterprise Security Controls

DjongGO includes five built-in enterprise security controls implemented purely with Go's standard library (`net/netip`, `crypto/hmac`, `crypto/rand`, `crypto/subtle`).

### 1. SSRF Guard (`IsSafeExternalURL`)

Validate external URLs before issuing outbound HTTP calls or webhooks:

```go
djonggo.IsSafeExternalURL("https://api.example.com/hook")    // true
djonggo.IsSafeExternalURL("http://localhost:8080/admin")     // false
djonggo.IsSafeExternalURL("http://10.0.0.5/internal")        // false (RFC1918)
djonggo.IsSafeExternalURL("http://169.254.169.254/latest/")  // false (link-local / cloud metadata)
djonggo.IsSafeExternalURL("http://[::1]/")                   // false (IPv6 loopback/private)
```

Allows only `http` and `https` URLs targeting public hosts, blocking `localhost`, `*.local`, loopback, RFC1918 private networks, link-local cloud metadata (`169.254.169.254`), CGNAT (`100.64.0.0/10`), unspecified/multicast ranges, and private/IPv4-mapped IPv6 addresses.

### 2. CSP + Per-Request Nonce & HSTS (`SecureHeadersWith`, `GenerateCSPNonce`)

Attach a per-request CSP nonce (stored in `c.Get("csp_nonce")`) and `Strict-Transport-Security`:

```go
app.Use(djonggo.SecureHeadersWith(djonggo.SecureHeadersOptions{
	EnableCSPNonce: true,
	HSTS:           "max-age=31536000; includeSubDomains",
}))
```

### 3. Token Revocation (`jti`) & Brute-Force Login Lockout (`Auth`)

Tokens signed by `app.Auth.SignToken()` automatically include a unique `jti` claim. Revoke tokens and enforce thread-safe brute-force login lockouts:

```go
token, _ := app.Auth.SignToken(map[string]any{"sub": "u1"}, time.Hour)
app.Auth.RevokeToken(token) // VerifyToken(token) now returns an error
app.Auth.IsRevoked(jti)     // true

// Brute-force lockout (default: 5 attempts, 15m window)
app.Auth.ConfigureLockout(5, 15*time.Minute)
if app.Auth.IsLockedOut(email) {
	c.JSON(429, map[string]any{"ok": false, "error": "Too many failed attempts"})
	return
}
app.Auth.RecordFailedLogin(email)
app.Auth.ResetLoginAttempts(email)
```

### 4. Automatic Secret Redaction (`RedactSecrets`)

Recursively deep-copies maps and slices while masking sensitive keys (`password`, `secret`, `token`, `authorization`, `cookie`, `set-cookie`, `api_key`, `apikey`, `x-api-key`) with `"[REDACTED]"`:

```go
safe := djonggo.RedactSecrets(map[string]any{
	"user":     "alice",
	"password": "secret-value",
	"headers":  map[string]string{"Authorization": "Bearer tok_1"},
})
```

### 5. Webhooks HMAC-SHA256 with Replay Window (`Webhooks`)

Sign, verify with a 300-second replay window, and dispatch SSRF-checked webhooks:

```go
hooks := djonggo.NewWebhooks("whsec_live_123")
ts := time.Now().Unix()
sig := hooks.Sign(payload, ts)
valid := hooks.Verify(payload, sig, ts, 300)

// Validates destination URL via IsSafeExternalURL() before dispatching
resp, err := hooks.Send("https://partner.example.com/webhook", payload)
```
