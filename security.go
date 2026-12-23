package djonggo

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// SecureHeadersOptions customizes the baseline OWASP security headers.
type SecureHeadersOptions struct {
	ContentSecurityPolicy string
	CSP                   string
	EnableCSPNonce        bool
	FrameOptions          string
	ReferrerPolicy        string
	StrictTransport       string
	HSTS                  string
}

// SecurityHeadersOptions is an alias for SecureHeadersOptions.
type SecurityHeadersOptions = SecureHeadersOptions

// GenerateCSPNonce returns a cryptographically random 16-byte base64 CSP nonce.
func GenerateCSPNonce() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

// SecureHeaders applies baseline OWASP security headers.
func SecureHeaders() Middleware {
	return SecureHeadersWith(SecureHeadersOptions{})
}

// SecureHeadersWith applies OWASP security headers with optional overrides,
// including CSP nonces and HSTS.
func SecureHeadersWith(opts SecureHeadersOptions) Middleware {
	frame := opts.FrameOptions
	if frame == "" {
		frame = "DENY"
	}
	referrer := opts.ReferrerPolicy
	if referrer == "" {
		referrer = "strict-origin-when-cross-origin"
	}
	csp := opts.CSP
	if csp == "" {
		csp = opts.ContentSecurityPolicy
	}
	if csp == "" {
		csp = "default-src 'self'"
	}
	hsts := opts.HSTS
	if hsts == "" {
		hsts = opts.StrictTransport
	}
	return func(c *Context, next func()) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", frame)
		h.Set("Referrer-Policy", referrer)
		reqCSP := csp
		if opts.EnableCSPNonce {
			nonce := GenerateCSPNonce()
			c.Set("csp_nonce", nonce)
			if strings.Contains(reqCSP, "{nonce}") {
				reqCSP = strings.ReplaceAll(reqCSP, "{nonce}", nonce)
			} else {
				reqCSP = reqCSP + "; script-src 'self' 'nonce-" + nonce + "'"
			}
		}
		h.Set("Content-Security-Policy", reqCSP)
		h.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		if hsts != "" {
			h.Set("Strict-Transport-Security", hsts)
		}
		next()
	}
}

// CorsOptions configures Cross-Origin Resource Sharing behavior.
type CorsOptions struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	MaxAgeSeconds    int
}

// Cors applies CORS response headers and handles OPTIONS preflight requests.
func Cors(opts CorsOptions) Middleware {
	origins := opts.AllowedOrigins
	if len(origins) == 0 {
		origins = []string{"*"}
	}
	methods := opts.AllowedMethods
	if len(methods) == 0 {
		methods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	}
	headers := opts.AllowedHeaders
	if len(headers) == 0 {
		headers = []string{"Content-Type", "Authorization", "X-CSRF-Token", "X-API-Key"}
	}
	methodsStr := strings.Join(methods, ", ")
	headersStr := strings.Join(headers, ", ")
	maxAge := ""
	if opts.MaxAgeSeconds > 0 {
		maxAge = strconv.Itoa(opts.MaxAgeSeconds)
	}

	return func(c *Context, next func()) {
		origin := c.Header("Origin")
		if strings.ContainsAny(origin, "\r\n\x00") {
			origin = ""
		}
		allowed := ""
		for _, o := range origins {
			if o == "*" {
				if opts.AllowCredentials && origin != "" {
					allowed = origin
				} else {
					allowed = "*"
				}
				break
			}
			if o == origin {
				allowed = origin
				break
			}
		}
		if allowed != "" {
			c.SetHeader("Access-Control-Allow-Origin", allowed)
			c.SetHeader("Vary", "Origin")
			c.SetHeader("Access-Control-Allow-Methods", methodsStr)
			c.SetHeader("Access-Control-Allow-Headers", headersStr)
			if opts.AllowCredentials {
				c.SetHeader("Access-Control-Allow-Credentials", "true")
			}
			if maxAge != "" {
				c.SetHeader("Access-Control-Max-Age", maxAge)
			}
		}
		if c.Request.Method == http.MethodOptions {
			c.Status = http.StatusNoContent
			c.Writer.WriteHeader(http.StatusNoContent)
			return
		}
		next()
	}
}

// Logger writes structured request logs to out (os.Stdout when nil).
func Logger(out io.Writer) Middleware {
	if out == nil {
		out = os.Stdout
	}
	return func(c *Context, next func()) {
		start := time.Now()
		next()
		dur := time.Since(start)
		_, _ = fmt.Fprintf(out, "[DjongGO] %s %s %d %s\n",
			c.Request.Method,
			c.Request.URL.Path,
			c.StatusCode(),
			dur.Round(time.Microsecond),
		)
	}
}

// CsrfOptions configures double-submit cookie CSRF protection.
type CsrfOptions struct {
	CookieName string
	HeaderName string
	Secure     bool
}

// CsrfProtection implements double-submit cookie CSRF protection. Safe methods
// (GET, HEAD, OPTIONS) issue a CSRF cookie when absent; mutating methods must
// send a matching token in the configured header.
func CsrfProtection(opts CsrfOptions) Middleware {
	cookieName := opts.CookieName
	if cookieName == "" {
		cookieName = "djong_csrf"
	}
	headerName := opts.HeaderName
	if headerName == "" {
		headerName = "X-CSRF-Token"
	}

	return func(c *Context, next func()) {
		method := c.Request.Method
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
			if _, err := c.Request.Cookie(cookieName); err != nil {
				token := GenerateSecret(16)
				c.SetCookie(&http.Cookie{
					Name:     cookieName,
					Value:    token,
					Path:     "/",
					HttpOnly: false,
					Secure:   opts.Secure,
					SameSite: http.SameSiteLaxMode,
				})
				c.Set("csrf_token", token)
			}
			next()
			return
		}

		cookie, err := c.Request.Cookie(cookieName)
		header := strings.TrimSpace(c.Header(headerName))
		if err != nil || cookie.Value == "" || header == "" ||
			subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(header)) != 1 {
			c.JSON(http.StatusForbidden, map[string]any{"ok": false, "error": "Invalid or missing CSRF token"})
			return
		}
		next()
	}
}

// RateLimitOptions configures per-client fixed-window rate limiting.
type RateLimitOptions struct {
	Max    int
	Window time.Duration
	KeyFn  func(*Context) string
}

// rateBucket tracks request count and window reset time for a rate-limit key.
type rateBucket struct {
	count   int
	resetAt time.Time
}

// RateLimit enforces a per-client request cap within a rolling time window.
func RateLimit(opts RateLimitOptions) Middleware {
	maxReq := opts.Max
	if maxReq <= 0 {
		maxReq = 100
	}
	window := opts.Window
	if window <= 0 {
		window = time.Minute
	}
	keyFn := opts.KeyFn
	if keyFn == nil {
		keyFn = clientIP
	}

	var mu sync.Mutex
	buckets := make(map[string]*rateBucket)

	return func(c *Context, next func()) {
		key := keyFn(c)
		now := time.Now()

		mu.Lock()
		// Opportunistically evict expired buckets when map grows.
		if len(buckets) > 1024 {
			for k, b := range buckets {
				if now.After(b.resetAt) {
					delete(buckets, k)
				}
			}
		}
		b, ok := buckets[key]
		if !ok || now.After(b.resetAt) {
			b = &rateBucket{count: 0, resetAt: now.Add(window)}
			buckets[key] = b
		}
		b.count++
		remaining := maxReq - b.count
		resetAt := b.resetAt
		mu.Unlock()

		c.SetHeader("X-RateLimit-Limit", strconv.Itoa(maxReq))
		if remaining < 0 {
			remaining = 0
		}
		c.SetHeader("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.SetHeader("X-RateLimit-Reset", strconv.FormatInt(resetAt.Unix(), 10))

		if b.count > maxReq {
			c.JSON(http.StatusTooManyRequests, map[string]any{"ok": false, "error": "Rate limit exceeded"})
			return
		}
		next()
	}
}

// clientIP extracts the client IP address from X-Forwarded-For or RemoteAddr.
func clientIP(c *Context) string {
	if xff := c.Header("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return c.Request.RemoteAddr
}

var (
	cgnatPrefix       = netip.MustParsePrefix("100.64.0.0/10")
	thisNetworkPrefix = netip.MustParsePrefix("0.0.0.0/8")
	reservedPrefix    = netip.MustParsePrefix("240.0.0.0/4")
)

// IsSafeExternalURL validates that rawURL uses http or https and does not target
// localhost, .local domains, or internal/private/link-local/unspecified/multicast/IPv4-mapped IPv6 addresses.
func IsSafeExternalURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(u.Hostname()), "."))
	if host == "" {
		return false
	}
	if host == "localhost" || host == "local" ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") {
		return false
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		if addr.Is4In6() ||
			addr.IsLoopback() ||
			addr.IsPrivate() ||
			addr.IsLinkLocalUnicast() ||
			addr.IsLinkLocalMulticast() ||
			addr.IsMulticast() ||
			addr.IsUnspecified() ||
			cgnatPrefix.Contains(addr) ||
			thisNetworkPrefix.Contains(addr) ||
			reservedPrefix.Contains(addr) {
			return false
		}
		return true
	}
	return true
}

// isSensitiveKey reports whether key matches a known secret or credential name.
func isSensitiveKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	switch k {
	case "password", "secret", "token", "authorization", "cookie", "set-cookie", "api_key", "apikey", "x-api-key":
		return true
	}
	for _, needle := range []string{"password", "secret", "token", "api_key", "apikey", "x-api-key"} {
		if strings.Contains(k, needle) {
			return true
		}
	}
	return false
}

// RedactSecrets returns a deep copy of data with sensitive keys recursively masked as "[REDACTED]".
func RedactSecrets(data map[string]any) map[string]any {
	if data == nil {
		return nil
	}
	out := make(map[string]any, len(data))
	for k, v := range data {
		if isSensitiveKey(k) {
			out[k] = "[REDACTED]"
			continue
		}
		out[k] = redactValue(v)
	}
	return out
}

// redactValue recursively masks sensitive fields within nested maps and slices.
func redactValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		return RedactSecrets(val)
	case map[string]string:
		cp := make(map[string]string, len(val))
		for k, s := range val {
			if isSensitiveKey(k) {
				cp[k] = "[REDACTED]"
			} else {
				cp[k] = s
			}
		}
		return cp
	case []any:
		cp := make([]any, len(val))
		for i, item := range val {
			cp[i] = redactValue(item)
		}
		return cp
	default:
		return v
	}
}
