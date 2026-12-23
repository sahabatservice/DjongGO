package djonggo

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultPBKDF2Iterations = 100000
	defaultPBKDF2KeyLen     = 32
	defaultMaxLoginAttempts = 5
	defaultLockoutWindow    = 15 * time.Minute
)

// loginAttempt tracks consecutive failed logins and lockout expiry for a key.
type loginAttempt struct {
	count       int
	lockedUntil time.Time
}

// Auth provides HMAC-SHA256 signed session tokens, token revocation (jti),
// brute-force login lockout, and PBKDF2-SHA256 password hashing using only
// the Go standard library.
type Auth struct {
	secret        []byte
	mu            sync.RWMutex
	revokedJTIs   map[string]int64
	loginAttempts map[string]*loginAttempt
	maxAttempts   int
	lockoutWindow time.Duration
}

// NewAuth creates an Auth helper with the provided secret. When secret is
// empty, a cryptographically random 32-byte hex secret is generated.
func NewAuth(secret string) *Auth {
	if secret == "" {
		secret = GenerateSecret(32)
	}
	return &Auth{
		secret:        []byte(secret),
		revokedJTIs:   make(map[string]int64),
		loginAttempts: make(map[string]*loginAttempt),
		maxAttempts:   defaultMaxLoginAttempts,
		lockoutWindow: defaultLockoutWindow,
	}
}

// GenerateSecret returns a cryptographically random hex string of n bytes.
func GenerateSecret(n int) string {
	if n < 16 {
		n = 16
	}
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// SignToken signs a JSON payload with HMAC-SHA256, a unique jti claim, and an expiration TTL.
func (a *Auth) SignToken(payload map[string]any, ttl time.Duration) (string, error) {
	body := make(map[string]any, len(payload)+3)
	for k, v := range payload {
		body[k] = v
	}
	now := time.Now().Unix()
	body["iat"] = now
	body["exp"] = time.Now().Add(ttl).Unix()
	if _, exists := body["jti"]; !exists {
		body["jti"] = GenerateSecret(16)
	}
	rawBytes, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	raw := base64.RawURLEncoding.EncodeToString(rawBytes)
	mac := hmac.New(sha256.New, a.secret)
	_, _ = mac.Write([]byte(raw))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return raw + "." + sig, nil
}

// VerifyToken validates an HMAC-SHA256 signed token, checks its expiration,
// and ensures its jti has not been revoked.
func (a *Auth) VerifyToken(token string) (map[string]any, error) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return nil, errors.New("invalid token format")
	}
	mac := hmac.New(sha256.New, a.secret)
	_, _ = mac.Write([]byte(parts[0]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[1])) {
		return nil, errors.New("invalid signature")
	}
	rawBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	var data map[string]any
	if err := json.Unmarshal(rawBytes, &data); err != nil {
		return nil, err
	}
	exp, _ := data["exp"].(float64)
	if int64(exp) < time.Now().Unix() {
		return nil, errors.New("token expired")
	}
	if jti, ok := data["jti"].(string); ok && jti != "" && a.IsRevoked(jti) {
		return nil, errors.New("token revoked")
	}
	return data, nil
}

// RevokeToken revokes either a full signed token (extracting its jti claim)
// or a raw jti identifier. Thread-safe.
func (a *Auth) RevokeToken(tokenOrJTI string) {
	tokenOrJTI = strings.TrimSpace(tokenOrJTI)
	if tokenOrJTI == "" {
		return
	}
	jti := tokenOrJTI
	var exp int64
	if parts := strings.SplitN(tokenOrJTI, ".", 2); len(parts) == 2 {
		if rawBytes, err := base64.RawURLEncoding.DecodeString(parts[0]); err == nil {
			var data map[string]any
			if err := json.Unmarshal(rawBytes, &data); err == nil {
				if id, ok := data["jti"].(string); ok && id != "" {
					jti = id
				}
				if e, ok := data["exp"].(float64); ok {
					exp = int64(e)
				}
			}
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.revokedJTIs == nil {
		a.revokedJTIs = make(map[string]int64)
	}
	if len(a.revokedJTIs) > 4096 {
		now := time.Now().Unix()
		for k, e := range a.revokedJTIs {
			if e > 0 && now > e {
				delete(a.revokedJTIs, k)
			}
		}
	}
	a.revokedJTIs[jti] = exp
}

// IsRevoked reports whether the given jti has been revoked. Thread-safe.
func (a *Auth) IsRevoked(jti string) bool {
	if jti == "" {
		return false
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.revokedJTIs == nil {
		return false
	}
	exp, ok := a.revokedJTIs[jti]
	if !ok {
		return false
	}
	if exp > 0 && time.Now().Unix() > exp {
		return false
	}
	return true
}

// ConfigureLockout customizes the brute-force lockout threshold and duration.
func (a *Auth) ConfigureLockout(maxAttempts int, lockoutWindow time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if maxAttempts > 0 {
		a.maxAttempts = maxAttempts
	}
	if lockoutWindow > 0 {
		a.lockoutWindow = lockoutWindow
	}
}

// RecordFailedLogin records a failed authentication attempt for key (e.g., email or IP)
// and returns true if the key is now locked out. Thread-safe.
func (a *Auth) RecordFailedLogin(key string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.loginAttempts == nil {
		a.loginAttempts = make(map[string]*loginAttempt)
	}
	maxAtt := a.maxAttempts
	if maxAtt <= 0 {
		maxAtt = defaultMaxLoginAttempts
	}
	window := a.lockoutWindow
	if window <= 0 {
		window = defaultLockoutWindow
	}
	now := time.Now()
	entry, ok := a.loginAttempts[key]
	if !ok {
		entry = &loginAttempt{}
		a.loginAttempts[key] = entry
	}
	if !entry.lockedUntil.IsZero() && now.Before(entry.lockedUntil) {
		return true
	}
	if !entry.lockedUntil.IsZero() && !now.Before(entry.lockedUntil) {
		entry.count = 0
		entry.lockedUntil = time.Time{}
	}
	entry.count++
	if entry.count >= maxAtt {
		entry.lockedUntil = now.Add(window)
		return true
	}
	return false
}

// IsLockedOut reports whether key is currently locked out due to repeated failed logins.
func (a *Auth) IsLockedOut(key string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.loginAttempts == nil {
		return false
	}
	entry, ok := a.loginAttempts[key]
	if !ok || entry.lockedUntil.IsZero() {
		return false
	}
	return time.Now().Before(entry.lockedUntil)
}

// ResetLoginAttempts clears failed login tracking and any active lockout for key.
func (a *Auth) ResetLoginAttempts(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.loginAttempts != nil {
		delete(a.loginAttempts, key)
	}
}

// pbkdf2SHA256 implements RFC 2898 PBKDF2 with HMAC-SHA256 using stdlib only.
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	dk := make([]byte, 0, numBlocks*hashLen)
	var blockIdx [4]byte

	for block := 1; block <= numBlocks; block++ {
		binary.BigEndian.PutUint32(blockIdx[:], uint32(block))
		prf := hmac.New(sha256.New, password)
		_, _ = prf.Write(salt)
		_, _ = prf.Write(blockIdx[:])
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)

		for i := 1; i < iter; i++ {
			prf.Reset()
			_, _ = prf.Write(u)
			u = prf.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

// HashPassword hashes a plaintext password with PBKDF2-HMAC-SHA256 and a random
// 16-byte salt. Format: "pbkdf2_sha256$<iter>$<saltHex>$<hashHex>".
func (a *Auth) HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	dk := pbkdf2SHA256([]byte(password), salt, defaultPBKDF2Iterations, defaultPBKDF2KeyLen)
	return fmt.Sprintf("pbkdf2_sha256$%d$%s$%s",
		defaultPBKDF2Iterations,
		hex.EncodeToString(salt),
		hex.EncodeToString(dk),
	), nil
}

// VerifyPassword verifies a plaintext password against a stored PBKDF2 hash
// using constant-time comparison.
func (a *Auth) VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2_sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < 1000 {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(parts[3])
	if err != nil || len(expected) == 0 {
		return false
	}
	dk := pbkdf2SHA256([]byte(password), salt, iter, len(expected))
	return subtle.ConstantTimeCompare(dk, expected) == 1
}

// RequireAuth returns a middleware that verifies a Bearer token (or "djong_session"
// cookie) and populates c.User. Unauthenticated requests receive 401.
func (a *Auth) RequireAuth() Middleware {
	return func(c *Context, next func()) {
		token := extractAuthToken(c.Request)
		if token == "" {
			c.JSON(http.StatusUnauthorized, map[string]any{"ok": false, "error": "Authentication required"})
			return
		}
		claims, err := a.VerifyToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, map[string]any{"ok": false, "error": "Invalid or expired token"})
			return
		}
		c.User = claims
		next()
	}
}

// extractAuthToken reads the bearer token from the Authorization header or djong_session cookie.
func extractAuthToken(r *http.Request) string {
	if authz := r.Header.Get("Authorization"); strings.HasPrefix(authz, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
	}
	if cookie, err := r.Cookie("djong_session"); err == nil {
		return strings.TrimSpace(cookie.Value)
	}
	return ""
}
