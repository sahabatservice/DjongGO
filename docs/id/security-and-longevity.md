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
