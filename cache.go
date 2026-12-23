package djonggo

import (
	"sync"
	"time"
)

// CacheOptions configures the in-memory TTL cache.
type CacheOptions struct {
	DefaultTTL time.Duration
	MaxEntries int
}

// cacheItem holds a cached value and its expiration timestamp.
type cacheItem struct {
	value     any
	expiresAt time.Time
}

// Cache is a thread-safe in-memory TTL key-value cache.
type Cache struct {
	defaultTTL time.Duration
	maxEntries int
	items      map[string]cacheItem
	mu         sync.RWMutex
}

// NewCache creates a new TTL Cache.
func NewCache(opts CacheOptions) *Cache {
	ttl := opts.DefaultTTL
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &Cache{
		defaultTTL: ttl,
		maxEntries: opts.MaxEntries,
		items:      make(map[string]cacheItem),
	}
}

// Set stores a value under key for the given ttl (or DefaultTTL when ttl <= 0).
func (c *Cache) Set(key string, value any, ttl time.Duration) {
	if ttl <= 0 {
		ttl = c.defaultTTL
	}
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.maxEntries > 0 && len(c.items) >= c.maxEntries {
		// Evict expired items first; if still full, drop an arbitrary key.
		for k, it := range c.items {
			if now.After(it.expiresAt) {
				delete(c.items, k)
			}
		}
		if len(c.items) >= c.maxEntries {
			for k := range c.items {
				if k != key {
					delete(c.items, k)
					break
				}
			}
		}
	}
	c.items[key] = cacheItem{value: value, expiresAt: now.Add(ttl)}
}

// Get retrieves a non-expired value from the cache.
func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	it, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(it.expiresAt) {
		c.Delete(key)
		return nil, false
	}
	return it.value, true
}

// Has reports whether a non-expired entry exists for key.
func (c *Cache) Has(key string) bool {
	_, ok := c.Get(key)
	return ok
}

// Delete removes key from the cache.
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}

// Clear removes all entries from the cache.
func (c *Cache) Clear() {
	c.mu.Lock()
	c.items = make(map[string]cacheItem)
	c.mu.Unlock()
}

// Sweep removes all expired entries and returns the number removed.
func (c *Cache) Sweep() int {
	now := time.Now()
	removed := 0
	c.mu.Lock()
	for k, it := range c.items {
		if now.After(it.expiresAt) {
			delete(c.items, k)
			removed++
		}
	}
	c.mu.Unlock()
	return removed
}

// Size returns the count of non-expired entries.
func (c *Cache) Size() int {
	c.Sweep()
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// GetOrSet returns the cached value for key or computes, caches, and returns it.
func (c *Cache) GetOrSet(key string, ttl time.Duration, fn func() (any, error)) (any, error) {
	if v, ok := c.Get(key); ok {
		return v, nil
	}
	v, err := fn()
	if err != nil {
		return nil, err
	}
	c.Set(key, v, ttl)
	return v, nil
}
