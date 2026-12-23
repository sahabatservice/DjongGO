**Bahasa:** [English](../security-and-longevity.md) | **Bahasa Indonesia**

# Keamanan & Jangka Panjang

DjongGO dirancang untuk pemeliharaan jangka panjang tanpa beban supply-chain eksternal dan dengan default keamanan berbasis OWASP.

## Kontrol Keamanan Bawaan

- **Header Keamanan Dasar**: `SecureHeaders()` aktif otomatis pada `djonggo.New(...)`, menetapkan `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Content-Security-Policy`, dan `Permissions-Policy`.
- **Batas Ukuran Body**: `app.MaxBodyBytes` default 1 MiB untuk mencegah kehabisan memori.
- **Mitigasi Slowloris**: `app.Serve` menetapkan `ReadHeaderTimeout: 10s` dan `IdleTimeout: 120s`.
- **Token Sesi HMAC-SHA256**: `app.Auth.SignToken` dan `app.Auth.VerifyToken` menggunakan `crypto/hmac` dengan perbandingan constant-time.
- **Hashing Password PBKDF2-SHA256**: Implementasi murni stdlib RFC 2898 PBKDF2 dengan 100.000 iterasi, salt acak 16-byte, dan `subtle.ConstantTimeCompare`.
- **RFC 6238 TOTP (2FA)**: `GenerateTOTPSecret`, `GenerateTOTP`, `VerifyTOTP`, dan `TOTPURI` untuk aplikasi autentikator.
- **Proteksi CSRF**: `CsrfProtection` memverifikasi cookie dan header double-submit untuk request mutasi.
- **Rate Limiting**: `RateLimit` membatasi request per IP klien dengan header `X-RateLimit-*`.
- **RBAC & API Key**: `NewRBAC()` mendukung izin wildcard (`*`, `posts:*`); `APIKeyAuth` memverifikasi kunci API secara constant-time.
- **Penjaga Path Traversal**: `ServeStatic` menolak `..`, null byte, dan path di luar direktori root.
- **Penjaga Formula Injection CSV**: `ToCSV` menetralkan sel yang diawali `=`, `+`, `-`, `@`, `\t`, atau `\r`.

## Ketahanan Zero-Dependency

Karena DjongGO hanya bergantung pada standard library Go (Go 1.22+), framework ini mewarisi jaminan kompatibilitas Go tanpa pohon dependensi pihak ketiga yang rapuh.

## Kontrol Keamanan Enterprise

DjongGO menyertakan lima kontrol keamanan tingkat enterprise bawaan yang diimplementasikan murni dengan standard library Go (`net/netip`, `crypto/hmac`, `crypto/rand`, `crypto/subtle`).

### 1. Pelindung SSRF (`IsSafeExternalURL`)

Validasi URL eksternal sebelum melakukan permintaan HTTP keluar atau mengirim webhook:

```go
djonggo.IsSafeExternalURL("https://api.example.com/hook")    // true
djonggo.IsSafeExternalURL("http://localhost:8080/admin")     // false
djonggo.IsSafeExternalURL("http://10.0.0.5/internal")        // false (RFC1918)
djonggo.IsSafeExternalURL("http://169.254.169.254/latest/")  // false (link-local / metadata cloud)
djonggo.IsSafeExternalURL("http://[::1]/")                   // false (loopback/privat IPv6)
```

Hanya mengizinkan URL `http` dan `https` ke host publik, serta memblokir `localhost`, `*.local`, loopback, jaringan privat RFC1918, metadata cloud link-local (`169.254.169.254`), CGNAT (`100.64.0.0/10`), rentang unspecified/multicast, dan alamat IPv6 privat/IPv4-mapped.

### 2. CSP + Nonce Per-Permintaan & HSTS (`SecureHeadersWith`, `GenerateCSPNonce`)

Tambahkan nonce CSP per permintaan (disimpan di `c.Get("csp_nonce")`) dan header `Strict-Transport-Security`:

```go
app.Use(djonggo.SecureHeadersWith(djonggo.SecureHeadersOptions{
	EnableCSPNonce: true,
	HSTS:           "max-age=31536000; includeSubDomains",
}))
```

### 3. Pencabutan Token (`jti`) & Penguncian Login Brute-Force (`Auth`)

Token dari `app.Auth.SignToken()` otomatis menyertakan klaim `jti` unik. Cabut token dan terapkan penguncian login brute-force yang thread-safe:

```go
token, _ := app.Auth.SignToken(map[string]any{"sub": "u1"}, time.Hour)
app.Auth.RevokeToken(token) // VerifyToken(token) berikutnya mengembalikan error
app.Auth.IsRevoked(jti)     // true

// Penguncian brute-force (default: 5 percobaan, jendela 15 menit)
app.Auth.ConfigureLockout(5, 15*time.Minute)
if app.Auth.IsLockedOut(email) {
	c.JSON(429, map[string]any{"ok": false, "error": "Too many failed attempts"})
	return
}
app.Auth.RecordFailedLogin(email)
app.Auth.ResetLoginAttempts(email)
```

### 4. Redaksi Rahasia Otomatis (`RedactSecrets`)

Menyalin map dan slice secara rekursif sambil menyamarkan key sensitif (`password`, `secret`, `token`, `authorization`, `cookie`, `set-cookie`, `api_key`, `apikey`, `x-api-key`) dengan `"[REDACTED]"`:

```go
safe := djonggo.RedactSecrets(map[string]any{
	"user":     "alice",
	"password": "secret-value",
	"headers":  map[string]string{"Authorization": "Bearer tok_1"},
})
```

### 5. Webhook HMAC-SHA256 dengan Jendela Replay (`Webhooks`)

Tandatangani, verifikasi dengan jendela replay 300 detik, dan kirim webhook dengan pemeriksaan SSRF:

```go
hooks := djonggo.NewWebhooks("whsec_live_123")
ts := time.Now().Unix()
sig := hooks.Sign(payload, ts)
valid := hooks.Verify(payload, sig, ts, 300)

// Memvalidasi URL tujuan melalui IsSafeExternalURL() sebelum mengirim
resp, err := hooks.Send("https://partner.example.com/webhook", payload)
```
