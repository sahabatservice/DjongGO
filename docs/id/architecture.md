**Bahasa:** [English](../architecture.md) | **Bahasa Indonesia**

# Arsitektur

DjongGO mengikuti arsitektur modular zero-dependency di mana setiap tanggung jawab berada dalam file Go kecil yang mudah diaudit di dalam paket `djonggo`.

## Struktur Paket

| File | Tanggung Jawab |
| --- | --- |
| `app.go` | Inti `App`, `Context`, segment router, grup route, siklus hidup plugin, pipeline HTTP |
| `schema.go` | Validator skema `S` yang dapat dikomposisi dan eksportir JSON Schema |
| `auth.go` | Token HMAC-SHA256, hashing password PBKDF2-SHA256 stdlib, `RequireAuth` |
| `totp.go` | Pembuatan, verifikasi, dan URI `otpauth://` TOTP RFC 6238 |
| `security.go` | `SecureHeaders`, `Cors`, `Logger`, `CsrfProtection`, `RateLimit` |
| `mcp.go` | Server MCP JSON-RPC 2.0 bawaan dan manifest `/__djong/llms.txt` |
| `plugins.go` | Bundel plugin standar `UseDefaults` yang dapat di-toggle |
| `cache.go` | Cache TTL dalam memori yang thread-safe dengan eviction |
| `jobs.go` | Antrean job berprioritas, retry backoff, Dead-Letter Queue, penjadwal interval |
| `events.go` | Event bus wildcard dipisahkan titik |
| `i18n.go` | Katalog terjemahan multi-bahasa dan deteksi locale request |
| `rbac.go` | Kontrol akses berbasis peran dan autentikasi API key constant-time |
| `db.go` | Antarmuka `DBAdapter` dan penyimpanan JSON `DjongDB` |
| `env.go` | Loader file `.env` dan helper env bertipe |
| `export.go` | Eksportir CSV aman dari formula injection dan NDJSON |
| `static.go` | Middleware file statis dengan penjaga path-traversal |
| `testing.go` | Wrapper `TestClient` in-process di atas `httptest` |

## Siklus Hidup Request

1. `ServeHTTP` membungkus `http.ResponseWriter` dalam `statusWriter`, mem-parsing query, memasang panic recovery, dan membatasi `MaxBodyBytes`.
2. Middleware global aktif (diambil snapshot-nya di bawah read lock) dieksekusi dalam urutan onion.
3. Terminal handler memeriksa `/__djong/health`, `/__djong/rpc/<action>`, lalu route segmen terdaftar secara berurutan.
4. Request yang tidak cocok mengembalikan respons JSON `404 Not Found`.
