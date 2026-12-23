**Languages:** **English** | [Bahasa Indonesia](./id/batteries-backend.md)

# Backend Batteries

Every `djonggo.App` ships with thread-safe, zero-dependency backend primitives ready out of the box.

## Overview

| Battery | Access | Capabilities |
| --- | --- | --- |
| Cache | `app.Cache` | In-memory TTL cache, `GetOrSet`, `Sweep`, max-entry eviction |
| Jobs | `app.Jobs` | Priority queue, retry with backoff, Dead-Letter Queue, interval scheduler |
| Events | `app.Events` | Pub/sub bus with `*`, `user.*`, `*.created`, and `**` wildcards |
| I18n | `app.I18n` | Multi-locale catalogs, `{{var}}` interpolation, `Accept-Language` detection |
| DjongDB | `app.DB` | In-memory JSON document store with optional atomic file persistence |
| DBAdapter | `app.RegisterDB` | Pluggable interface for SQL/PostgreSQL/SQLite drivers |
| Env | `djonggo.LoadEnv` | `.env` parser + typed `Env`, `EnvInt`, `EnvBool` helpers |
| Export | `djonggo.ToCSV` / `ToNDJSON` | Formula-injection safe CSV and NDJSON serializers |

## Cache

```go
app.Cache.Set("rate:usd", 15800, 5*time.Minute)
val, err := app.Cache.GetOrSet("stats", time.Minute, func() (any, error) {
	return map[string]any{"active": 42}, nil
})
```

## Background Jobs & Scheduler

```go
app.Jobs.Register("email.send", func(payload map[string]any) error {
	return nil
})
app.Jobs.Enqueue("email.send", map[string]any{"to": "dev@example.com"}, djonggo.EnqueueOptions{
	Priority:   10,
	MaxRetries: 3,
})
app.Jobs.Drain()
```

Failed jobs that exhaust retries are captured in `app.Jobs.DeadLetters()`.

## Wildcard Event Bus

```go
unsub := app.Events.On("order.*", func(event string, payload any) {
	// Handles order.created, order.paid, etc.
})
defer unsub()
app.Events.Emit("order.created", map[string]any{"id": "ord_1"})
```

## DjongDB & Pluggable Adapters

```go
rec, _ := app.DB.Insert("tasks", map[string]any{"title": "Ship v1", "done": false})
found, _ := app.DB.FindByID("tasks", rec["id"].(string))
```

For production SQL databases, implement `djonggo.DBAdapter` (`Name`, `Ping`, `Close`) and register it with `app.RegisterDB("primary", adapter)`.

## Advanced Batteries

### SSE Realtime (`LiveHub` + `/__djong/live`)

Thread-safe Server-Sent Events pub/sub hub and wire frame formatter (`FormatSSE`), streamed at `GET /__djong/live`:

```go
hub := djonggo.NewLiveHub()
frame := djonggo.FormatSSE("orders.created", map[string]any{"id": "ord_1"}, "1")
```

### Native RFC 6455 WebSocket (`ComputeWSAcceptKey`, `EncodeWSFrame`, `DecodeWSFrame`)

Pure standard-library RFC 6455 handshake and frame codec supporting text, binary, close, ping, and pong opcodes:

```go
accept := djonggo.ComputeWSAcceptKey(clientKey)
frame := djonggo.EncodeWSFrame([]byte("hello"), djonggo.WSOpcodeText)
opcode, payload, err := djonggo.DecodeWSFrame(frame)
```

### Zero-SDK AI Client (`AIClient`)

OpenAI-compatible chat completions client over `net/http` with built-in SSRF validation (`IsSafeExternalURL`) and injectable `Transport`:

```go
ai := djonggo.NewAIClient(djonggo.AIClientOptions{
	APIKey: os.Getenv("OPENAI_API_KEY"),
	Model:  "gpt-4o-mini",
})
```

### Telemetry & Prometheus (`Telemetry` + `/__djong/metrics`)

Thread-safe HTTP metrics collector with middleware and Prometheus text exposition output at `GET /__djong/metrics`:

```go
telemetry := djonggo.NewTelemetry()
app.Use(telemetry.Middleware())
```

### Circuit Breaker (`CircuitBreaker`)

Protect downstream calls with `StateClosed`, `StateOpen`, and `StateHalfOpen` (`CLOSED` / `OPEN` / `HALF_OPEN`) transitions, returning `ErrCircuitOpen` when tripped:

```go
breaker := djonggo.NewCircuitBreaker(djonggo.CircuitBreakerOptions{
	FailureThreshold: 5,
	ResetTimeout:     30 * time.Second,
	HalfOpenMaxCalls: 1,
})
```

### Visual Studio UI (`/__djong/studio`)

Inspect registered routes, RPC actions, plugins, and health metrics in the built-in browser dashboard at `GET /__djong/studio`.
