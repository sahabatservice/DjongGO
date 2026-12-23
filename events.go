package djonggo

import (
	"strings"
	"sync"
	"sync/atomic"
)

// EventHandler receives the emitted event name and payload.
type EventHandler func(event string, payload any)

// eventListener stores a registered subscription's identifier, pattern, and callback.
type eventListener struct {
	id      uint64
	pattern string
	once    bool
	fn      EventHandler
}

// Events is a thread-safe publish/subscribe bus supporting dot-separated
// wildcard patterns (e.g., "*", "user.*", "*.created").
type Events struct {
	listeners []*eventListener
	seq       atomic.Uint64
	mu        sync.RWMutex
}

// NewEvents creates a new Events bus.
func NewEvents() *Events {
	return &Events{}
}

// On subscribes h to events matching pattern and returns an unsubscribe func.
func (e *Events) On(pattern string, h EventHandler) func() {
	return e.subscribe(pattern, h, false)
}

// Once subscribes h to the first matching event and returns an unsubscribe func.
func (e *Events) Once(pattern string, h EventHandler) func() {
	return e.subscribe(pattern, h, true)
}

// subscribe registers an event listener and returns a closure that removes it.
func (e *Events) subscribe(pattern string, h EventHandler, once bool) func() {
	id := e.seq.Add(1)
	e.mu.Lock()
	e.listeners = append(e.listeners, &eventListener{
		id:      id,
		pattern: pattern,
		once:    once,
		fn:      h,
	})
	e.mu.Unlock()
	return func() { e.remove(id) }
}

// remove unregisters the listener with the given id.
func (e *Events) remove(id uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	kept := e.listeners[:0]
	for _, l := range e.listeners {
		if l.id != id {
			kept = append(kept, l)
		}
	}
	e.listeners = kept
}

// Emit dispatches event to every matching listener and returns the count invoked.
func (e *Events) Emit(event string, payload any) int {
	e.mu.Lock()
	var matched []*eventListener
	var kept []*eventListener
	for _, l := range e.listeners {
		if matchEventPattern(l.pattern, event) {
			matched = append(matched, l)
			if !l.once {
				kept = append(kept, l)
			}
		} else {
			kept = append(kept, l)
		}
	}
	e.listeners = kept
	e.mu.Unlock()

	for _, l := range matched {
		if l.fn != nil {
			l.fn(event, payload)
		}
	}
	return len(matched)
}

// ListenerCount returns the number of listeners registered for pattern (or all
// listeners when pattern is empty).
func (e *Events) ListenerCount(pattern string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if pattern == "" {
		return len(e.listeners)
	}
	n := 0
	for _, l := range e.listeners {
		if l.pattern == pattern {
			n++
		}
	}
	return n
}

// matchEventPattern reports whether event matches a dot-separated wildcard pattern.
func matchEventPattern(pattern, event string) bool {
	if pattern == "*" || pattern == event {
		return true
	}
	pParts := strings.Split(pattern, ".")
	eParts := strings.Split(event, ".")
	if len(pParts) != len(eParts) {
		if len(pParts) > 0 && pParts[len(pParts)-1] == "**" {
			prefix := pParts[:len(pParts)-1]
			if len(eParts) < len(prefix) {
				return false
			}
			for i, p := range prefix {
				if p != "*" && p != eParts[i] {
					return false
				}
			}
			return true
		}
		return false
	}
	for i := range pParts {
		if pParts[i] != "*" && pParts[i] != eParts[i] {
			return false
		}
	}
	return true
}
