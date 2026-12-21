package djonggo

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

// LiveEvent represents a single Server-Sent Event broadcast through LiveHub.
type LiveEvent struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
	ID    string `json:"id,omitempty"`
}

// LiveHub manages thread-safe Server-Sent Events (SSE) subscriptions and broadcasts.
type LiveHub struct {
	mu   sync.RWMutex
	subs map[uint64]chan LiveEvent
	next uint64
}

// NewLiveHub creates a new thread-safe LiveHub.
func NewLiveHub() *LiveHub {
	return &LiveHub{
		subs: make(map[uint64]chan LiveEvent),
	}
}

// FormatSSE formats an event name, payload, and optional event ID into a standard
// Server-Sent Events wire frame terminated by a blank line.
func FormatSSE(event string, data any, id ...string) string {
	var b strings.Builder
	if len(id) > 0 && id[0] != "" {
		cleanID := strings.NewReplacer("\r", "", "\n", "").Replace(id[0])
		b.WriteString("id: ")
		b.WriteString(cleanID)
		b.WriteByte('\n')
	}
	if event != "" {
		cleanEv := strings.NewReplacer("\r", "", "\n", "").Replace(event)
		b.WriteString("event: ")
		b.WriteString(cleanEv)
		b.WriteByte('\n')
	}

	var payload string
	switch v := data.(type) {
	case string:
		payload = v
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			payload = "{}"
		} else {
			payload = string(raw)
		}
	}

	lines := strings.Split(strings.ReplaceAll(payload, "\r\n", "\n"), "\n")
	for _, line := range lines {
		b.WriteString("data: ")
		b.WriteString(line)
		b.WriteByte('\n')
	}
	b.WriteByte('\n')
	return b.String()
}

// Subscribe registers a new SSE listener and returns a receive-only channel along
// with an idempotent unsubscribe function.
func (h *LiveHub) Subscribe() (<-chan LiveEvent, func()) {
	ch := make(chan LiveEvent, 32)
	h.mu.Lock()
	h.next++
	id := h.next
	h.subs[id] = ch
	h.mu.Unlock()

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			h.mu.Lock()
			if sub, ok := h.subs[id]; ok {
				delete(h.subs, id)
				close(sub)
			}
			h.mu.Unlock()
		})
	}
	return ch, unsub
}

// Publish broadcasts an event to all active subscribers without blocking slow clients.
// It returns the number of subscribers that received the event.
func (h *LiveHub) Publish(event string, data any) int {
	ev := LiveEvent{Event: event, Data: data}
	h.mu.RLock()
	defer h.mu.RUnlock()
	delivered := 0
	for _, ch := range h.subs {
		select {
		case ch <- ev:
			delivered++
		default:
		}
	}
	return delivered
}

// ClientCount returns the number of currently subscribed SSE clients.
func (h *LiveHub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subs)
}

// ServeSSE upgrades a Context response into a text/event-stream connection and
// streams published events until the client disconnects.
func (h *LiveHub) ServeSSE(c *Context) {
	c.SetHeader("Content-Type", "text/event-stream")
	c.SetHeader("Cache-Control", "no-cache")
	c.SetHeader("Connection", "keep-alive")
	c.SetHeader("X-Accel-Buffering", "no")
	c.Status = http.StatusOK
	c.Writer.WriteHeader(http.StatusOK)

	flusher, canFlush := c.Writer.(http.Flusher)
	ch, unsub := h.Subscribe()
	defer unsub()

	_, _ = c.Writer.Write([]byte(": connected\n\n"))
	if canFlush {
		flusher.Flush()
	}

	ctxDone := c.Request.Context().Done()
	for {
		select {
		case <-ctxDone:
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			_, _ = c.Writer.Write([]byte(FormatSSE(ev.Event, ev.Data, ev.ID)))
			if canFlush {
				flusher.Flush()
			}
		}
	}
}
