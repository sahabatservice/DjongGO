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
