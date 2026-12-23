**Bahasa:** [English](../batteries-backend.md) | **Bahasa Indonesia**

# Baterai Backend

Setiap `djonggo.App` dilengkapi primitif backend siap pakai yang thread-safe dan bebas dependensi eksternal.

## Ringkasan

| Baterai | Akses | Kemampuan |
| --- | --- | --- |
| Cache | `app.Cache` | Cache TTL dalam memori, `GetOrSet`, `Sweep`, batas entri |
| Jobs | `app.Jobs` | Antrean prioritas, retry dengan backoff, Dead-Letter Queue, penjadwal interval |
| Events | `app.Events` | Event bus pub/sub dengan wildcard `*`, `user.*`, `*.created`, dan `**` |
| I18n | `app.I18n` | Katalog multi-bahasa, interpolasi `{{var}}`, deteksi `Accept-Language` |
| DjongDB | `app.DB` | Penyimpanan dokumen JSON dalam memori dengan persistensi file atomik opsional |
| DBAdapter | `app.RegisterDB` | Antarmuka pluggable untuk driver SQL/PostgreSQL/SQLite |
| Env | `djonggo.LoadEnv` | Parser `.env` + helper bertipe `Env`, `EnvInt`, `EnvBool` |
| Export | `djonggo.ToCSV` / `ToNDJSON` | Serializer CSV aman dari formula injection dan NDJSON |

## Cache

```go
app.Cache.Set("rate:usd", 15800, 5*time.Minute)
val, err := app.Cache.GetOrSet("stats", time.Minute, func() (any, error) {
	return map[string]any{"active": 42}, nil
})
```

## Antrean Job & Penjadwal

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

Job yang tetap gagal setelah seluruh percobaan retry habis otomatis masuk ke `app.Jobs.DeadLetters()`.

## Event Bus Wildcard

```go
unsub := app.Events.On("order.*", func(event string, payload any) {
	// Menangani order.created, order.paid, dll.
})
defer unsub()
app.Events.Emit("order.created", map[string]any{"id": "ord_1"})
```

## DjongDB & Adapter Pluggable

```go
rec, _ := app.DB.Insert("tasks", map[string]any{"title": "Rilis v1", "done": false})
found, _ := app.DB.FindByID("tasks", rec["id"].(string))
```

Untuk database SQL produksi, implementasikan `djonggo.DBAdapter` (`Name`, `Ping`, `Close`) dan daftarkan lewat `app.RegisterDB("primary", adapter)`.

## Baterai Lanjutan

### SSE Realtime (`LiveHub` + `/__djong/live`)

Hub pub/sub Server-Sent Events yang thread-safe dan pemformat frame (`FormatSSE`), disiarkan melalui `GET /__djong/live`:

```go
hub := djonggo.NewLiveHub()
frame := djonggo.FormatSSE("orders.created", map[string]any{"id": "ord_1"}, "1")
```

### WebSocket Native RFC 6455 (`ComputeWSAcceptKey`, `EncodeWSFrame`, `DecodeWSFrame`)

Handshake dan codec frame RFC 6455 murni standard library yang mendukung opcode text, binary, close, ping, dan pong:

```go
accept := djonggo.ComputeWSAcceptKey(clientKey)
frame := djonggo.EncodeWSFrame([]byte("hello"), djonggo.WSOpcodeText)
opcode, payload, err := djonggo.DecodeWSFrame(frame)
```

### Klien AI Zero-SDK (`AIClient`)

Klien chat completions OpenAI-compatible berbasis `net/http` dengan validasi SSRF bawaan (`IsSafeExternalURL`) dan `Transport` yang dapat diinjeksi:

```go
ai := djonggo.NewAIClient(djonggo.AIClientOptions{
	APIKey: os.Getenv("OPENAI_API_KEY"),
	Model:  "gpt-4o-mini",
})
```

### Telemetri & Prometheus (`Telemetry` + `/__djong/metrics`)

Pengumpul metrik HTTP yang thread-safe lengkap dengan middleware dan keluaran format teks Prometheus pada `GET /__djong/metrics`:

```go
telemetry := djonggo.NewTelemetry()
app.Use(telemetry.Middleware())
```

### Circuit Breaker (`CircuitBreaker`)

Lindungi panggilan hilir dengan transisi `StateClosed`, `StateOpen`, dan `StateHalfOpen` (`CLOSED` / `OPEN` / `HALF_OPEN`), mengembalikan `ErrCircuitOpen` saat sirkuit terbuka:

```go
breaker := djonggo.NewCircuitBreaker(djonggo.CircuitBreakerOptions{
	FailureThreshold: 5,
	ResetTimeout:     30 * time.Second,
	HalfOpenMaxCalls: 1,
})
```

### Visual Studio UI (`/__djong/studio`)

Periksa daftar route, RPC actions, plugin, dan metrik kesehatan runtime melalui dashboard browser bawaan di `GET /__djong/studio`.
