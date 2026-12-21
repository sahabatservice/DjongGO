**Bahasa:** [English](../api-reference.md) | **Bahasa Indonesia**

# Referensi API

Seluruh tipe dan fungsi berada di paket `djonggo` (`github.com/sahabatservice/DjongGO`).

## Aplikasi Inti

| Simbol | Deskripsi |
| --- | --- |
| `New(name string) *App` | Membuat App dengan `SecureHeaders`, `Auth`, `Cache`, `Jobs`, `Events`, `I18n`, `DB` |
| `(*App).Use(mw Middleware) *App` | Mendaftarkan middleware global bergaya onion |
| `(*App).Get / Post / Put / Patch / Delete / Handle` | Mendaftarkan route HTTP dengan segmen `:param` dan `*` |
| `(*App).Group(prefix string, mws ...Middleware) *Group` | Membuat grup route dengan prefix dan middleware bersama |
| `(*App).Action / ActionSchema` | Mendaftarkan endpoint Zero-API RPC di `/__djong/rpc/<name>` |
| `(*App).EnableMCP() *App` | Memasang `/__djong/mcp` dan `/__djong/llms.txt` |
| `(*App).UseDefaults(opts ...DefaultsOptions) *App` | Memasang paket plugin standar yang dapat di-toggle |
| `(*App).Inspect() map[string]any` | Mengembalikan snapshot route, aksi, dan plugin |
| `(*App).ServeHTTP(w, r)` | Mengimplementasikan `http.Handler` |
| `(*App).Listen(host string, port int) error` | Menjalankan server HTTP dengan fallback port otomatis |
| `(*App).Shutdown(ctx context.Context) error` | Menghentikan server HTTP dan penjadwal job secara graceful |

## Skema (`S`)

| Builder | Metode |
| --- | --- |
| `S.String()` | `Optional()`, `Default(v)`, `Min(n)`, `Max(n)`, `Email()`, `Trim()`, `Pattern(re)` |
| `S.Number()` / `S.Int()` | `Optional()`, `Default(v)`, `Min(v)`, `Max(v)` |
| `S.Bool()` | `Optional()`, `Default(v)` |
| `S.Enum(vals...)` | `Optional()`, `Default(v)` |
| `S.Array(item)` | `Optional()`, `Min(n)`, `Max(n)` |
| `S.Object(fields)` | `Optional()`, menghapus key tak dikenal, mengekspor `ToJSONSchema()` |

## Keamanan, Auth & Baterai

- **Auth**: `NewAuth`, `GenerateSecret`, `SignToken`, `VerifyToken`, `HashPassword`, `VerifyPassword`, `RequireAuth`
- **TOTP**: `GenerateTOTPSecret`, `GenerateTOTP`, `VerifyTOTP`, `TOTPURI`
- **Keamanan**: `SecureHeaders`, `SecureHeadersWith`, `Cors`, `Logger`, `CsrfProtection`, `RateLimit`, `ServeStatic`
- **RBAC**: `NewRBAC`, `DefineRole`, `Can`, `RequirePermission`, `APIKeyAuth`
- **Baterai**: `NewCache`, `NewJobs`, `NewEvents`, `NewI18n`, `NewDjongDB`, `ParseEnv`, `LoadEnv`, `Env`, `EnvInt`, `EnvBool`, `ToCSV`, `ToNDJSON`
- **Testing**: `NewTestClient`, `(*TestClient).Get`, `PostJSON`, `RPC`, `Do`
