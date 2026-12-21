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
