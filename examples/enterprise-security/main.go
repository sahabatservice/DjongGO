// Example enterprise-security demonstrates OWASP security headers with per-request
// CSP nonces and HSTS, SSRF URL validation, brute-force login lockout, token
// revocation (jti), and recursive secret redaction using only the Go standard library.
package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/sahabatservice/DjongGO"
)

func main() {
	app := djonggo.New("Enterprise Security Example")

	// Apply hardened OWASP headers with a fresh per-request CSP nonce and HSTS.
	app.Use(djonggo.SecureHeadersWith(djonggo.SecureHeadersOptions{
		CSP:            "default-src 'self'; script-src 'self' 'nonce-{nonce}'",
		EnableCSPNonce: true,
		FrameOptions:   "DENY",
		ReferrerPolicy: "strict-origin-when-cross-origin",
		HSTS:           "max-age=31536000; includeSubDomains; preload",
	}))

	// Lock out an account for 5 minutes after 3 consecutive failed login attempts.
	app.Auth.ConfigureLockout(3, 5*time.Minute)

	demoEmail := "admin@example.com"
	passwordHash, err := app.Auth.HashPassword("S3cur3!Pass")
	if err != nil {
		log.Fatalf("failed to hash demo password: %v", err)
	}

	// Render a minimal page that embeds the per-request CSP nonce.
	app.Get("/", func(c *djonggo.Context) {
		nonceVal, _ := c.Get("csp_nonce")
		nonce, _ := nonceVal.(string)
		page := fmt.Sprintf(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>DjongGO Enterprise Security</title></head>
<body>
  <h1>DjongGO Enterprise Security Example</h1>
  <p>CSP Nonce: <code>%s</code></p>
  <script nonce="%s">console.log("CSP nonce verified");</script>
</body>
</html>`, nonce, nonce)
		c.HTML(http.StatusOK, page)
	})

	// Authenticate a user with brute-force lockout protection and signed tokens.
	app.Post("/auth/login", func(c *djonggo.Context) {
		email, _ := c.Body["email"].(string)
		password, _ := c.Body["password"].(string)
		email = strings.ToLower(strings.TrimSpace(email))
		if email == "" || password == "" {
			c.JSON(http.StatusBadRequest, map[string]any{
				"ok":    false,
				"error": "email and password are required",
			})
			return
		}

		if app.Auth.IsLockedOut(email) {
			c.JSON(http.StatusTooManyRequests, map[string]any{
				"ok":    false,
				"error": "Account temporarily locked due to repeated failed logins",
			})
			return
		}

		if email != demoEmail || !app.Auth.VerifyPassword(password, passwordHash) {
			locked := app.Auth.RecordFailedLogin(email)
			status := http.StatusUnauthorized
			msg := "Invalid credentials"
			if locked {
				status = http.StatusTooManyRequests
				msg = "Account locked after too many failed attempts"
			}
			c.JSON(status, map[string]any{
				"ok":     false,
				"error":  msg,
				"locked": locked,
			})
			return
		}

		app.Auth.ResetLoginAttempts(email)
		token, err := app.Auth.SignToken(map[string]any{
			"sub":  email,
			"role": "admin",
		}, time.Hour)
		if err != nil {
			c.JSON(http.StatusInternalServerError, map[string]any{
				"ok":    false,
				"error": "Failed to sign session token",
			})
			return
		}

		c.JSON(http.StatusOK, map[string]any{
			"ok":    true,
			"token": token,
		})
	})

	// Return claims for the currently authenticated caller.
	app.Get("/api/me", func(c *djonggo.Context) {
		c.JSON(http.StatusOK, map[string]any{
			"ok":   true,
			"user": c.User,
		})
	}, app.Auth.RequireAuth())

	// Revoke the caller's active Bearer token immediately via its jti claim.
	app.Post("/auth/logout", func(c *djonggo.Context) {
		authz := c.Header("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
		app.Auth.RevokeToken(token)

		jti, _ := c.User["jti"].(string)
		c.JSON(http.StatusOK, map[string]any{
			"ok":      true,
			"revoked": app.Auth.IsRevoked(jti),
			"jti":     jti,
		})
	}, app.Auth.RequireAuth())

	// Validate outbound destination URLs against the SSRF guard.
	app.Post("/api/fetch-check", func(c *djonggo.Context) {
		target, _ := c.Body["url"].(string)
		safe := djonggo.IsSafeExternalURL(target)
		status := http.StatusOK
		if !safe {
			status = http.StatusForbidden
		}
		c.JSON(status, map[string]any{
			"ok":   safe,
			"url":  target,
			"safe": safe,
		})
	})

	// Sanitize sensitive fields recursively before writing audit logs.
	app.Post("/api/audit-log", func(c *djonggo.Context) {
		sanitized := djonggo.RedactSecrets(c.Body)
		c.JSON(http.StatusOK, map[string]any{
			"ok":       true,
			"redacted": sanitized,
		})
	})

	port := djonggo.EnvInt("PORT", 3001)
	log.Printf("Enterprise Security Example listening on http://127.0.0.1:%d", port)
	if err := app.Listen("127.0.0.1", port); err != nil {
		log.Fatal(err)
	}
}
