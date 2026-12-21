// Package misscache remembers recent upstream lookups (typically ones that found nothing,
// or nothing more) so an upstream service is not asked the same question on every request.
package misscache

import (
	"sync"
	"time"
)

// pruneThreshold is the number of entries above which expired entries are swept on Add.
const pruneThreshold = 1024

// Cache is a concurrency-safe set of keys that expire after a fixed TTL.
// A zero or negative TTL disables the cache: nothing is remembered.
type Cache struct {
	mu      sync.Mutex
	ttl     time.Duration
	expiry  map[string]time.Time
	nowFunc func() time.Time
}

// New creates a cache whose entries expire after ttl.
func New(ttl time.Duration) *Cache {
	return &Cache{
		ttl:     ttl,
		expiry:  make(map[string]time.Time),
		nowFunc: time.Now,
	}
}

// Contains reports whether key was added less than the TTL ago.
func (c *Cache) Contains(key string) bool {
	if c == nil || c.ttl <= 0 {
		return false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	expiresAt, ok := c.expiry[key]
	if !ok {
		return false
	}
	if !c.nowFunc().Before(expiresAt) {
		delete(c.expiry, key)
		return false
	}
	return true
}

// Add remembers key for the TTL.
func (c *Cache) Add(key string) {
	if c == nil || c.ttl <= 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.nowFunc()
	if len(c.expiry) >= pruneThreshold {
		for k, expiresAt := range c.expiry {
			if !now.Before(expiresAt) {
				delete(c.expiry, k)
			}
		}
	}
	c.expiry[key] = now.Add(c.ttl)
}
