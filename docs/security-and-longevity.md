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
