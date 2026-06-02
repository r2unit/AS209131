package cache

import (
	"sync"
	"time"
)

type entry struct {
	value     any
	fetchedAt time.Time
}

type Cache struct {
	mu   sync.RWMutex
	data map[string]entry
	ttl  time.Duration
}

func New(ttl time.Duration) *Cache {
	return &Cache{
		data: make(map[string]entry),
		ttl:  ttl,
	}
}

// Get returns the cached value and when it was stored.
// The second return is false when the entry is missing or expired.
func (c *Cache) Get(key string) (any, time.Time, bool) {
	c.mu.RLock()
	e, ok := c.data[key]
	c.mu.RUnlock()

	if !ok || time.Since(e.fetchedAt) >= c.ttl {
		return nil, time.Time{}, false
	}
	return e.value, e.fetchedAt, true
}

// Set stores a value under key with the current timestamp.
func (c *Cache) Set(key string, value any) time.Time {
	now := time.Now().UTC()
	c.mu.Lock()
	c.data[key] = entry{value: value, fetchedAt: now}
	c.mu.Unlock()
	return now
}

// GetStale returns any stored entry regardless of age.
// Useful for serving old data when a refresh fails.
func (c *Cache) GetStale(key string) (any, time.Time, bool) {
	c.mu.RLock()
	e, ok := c.data[key]
	c.mu.RUnlock()
	if !ok {
		return nil, time.Time{}, false
	}
	return e.value, e.fetchedAt, true
}
