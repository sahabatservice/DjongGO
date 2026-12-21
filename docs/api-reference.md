**Languages:** **English** | [Bahasa Indonesia](./id/api-reference.md)

# API Reference

All types and functions belong to package `djonggo` (`github.com/sahabatservice/DjongGO`).

## Core Application

| Symbol | Description |
| --- | --- |
| `New(name string) *App` | Creates an App with `SecureHeaders`, `Auth`, `Cache`, `Jobs`, `Events`, `I18n`, `DB` |
| `(*App).Use(mw Middleware) *App` | Registers global onion middleware |
| `(*App).Get / Post / Put / Patch / Delete / Handle` | Registers HTTP routes with `:param` and `*` segments |
| `(*App).Group(prefix string, mws ...Middleware) *Group` | Creates a prefixed route group |
| `(*App).Action / ActionSchema` | Registers Zero-API RPC endpoints at `/__djong/rpc/<name>` |
| `(*App).EnableMCP() *App` | Mounts `/__djong/mcp` and `/__djong/llms.txt` |
| `(*App).UseDefaults(opts ...DefaultsOptions) *App` | Installs default toggleable plugins |
| `(*App).Inspect() map[string]any` | Returns routes, actions, and plugins snapshot |
| `(*App).ServeHTTP(w, r)` | Implements `http.Handler` |
| `(*App).Listen(host string, port int) error` | Starts HTTP server with auto-port fallback |
| `(*App).Shutdown(ctx context.Context) error` | Gracefully stops HTTP server and job scheduler |

## Schema (`S`)

| Builder | Methods |
| --- | --- |
| `S.String()` | `Optional()`, `Default(v)`, `Min(n)`, `Max(n)`, `Email()`, `Trim()`, `Pattern(re)` |
| `S.Number()` / `S.Int()` | `Optional()`, `Default(v)`, `Min(v)`, `Max(v)` |
| `S.Bool()` | `Optional()`, `Default(v)` |
| `S.Enum(vals...)` | `Optional()`, `Default(v)` |
| `S.Array(item)` | `Optional()`, `Min(n)`, `Max(n)` |
| `S.Object(fields)` | `Optional()`, strips unknown keys, exports `ToJSONSchema()` |

## Security, Auth & Batteries

- **Auth**: `NewAuth`, `GenerateSecret`, `SignToken`, `VerifyToken`, `HashPassword`, `VerifyPassword`, `RequireAuth`
- **TOTP**: `GenerateTOTPSecret`, `GenerateTOTP`, `VerifyTOTP`, `TOTPURI`
- **Security**: `SecureHeaders`, `SecureHeadersWith`, `Cors`, `Logger`, `CsrfProtection`, `RateLimit`, `ServeStatic`
- **RBAC**: `NewRBAC`, `DefineRole`, `Can`, `RequirePermission`, `APIKeyAuth`
- **Batteries**: `NewCache`, `NewJobs`, `NewEvents`, `NewI18n`, `NewDjongDB`, `ParseEnv`, `LoadEnv`, `Env`, `EnvInt`, `EnvBool`, `ToCSV`, `ToNDJSON`
- **Testing**: `NewTestClient`, `(*TestClient).Get`, `PostJSON`, `RPC`, `Do`
