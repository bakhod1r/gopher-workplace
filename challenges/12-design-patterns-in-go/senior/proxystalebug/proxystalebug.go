// Package proxystalebug — Gopher Workplace challenge.
package proxystalebug

import "time"

// Loader is the expensive subject the proxy stands in front of.
type Loader interface {
	Load(key string) (string, error)
}

// LoaderFunc adapts a function to Loader.
type LoaderFunc func(key string) (string, error)

// Load implements Loader.
func (f LoaderFunc) Load(key string) (string, error) { return f(key) }

type entry struct {
	val       string
	expiresAt time.Time
}

// TTLCache is a caching proxy whose entries expire. An entry is valid for ttl
// after the load that produced it, and not a moment longer: the cached value is
// a snapshot of the origin taken at that instant, so its age is measured from
// the load, never from the last read.
type TTLCache struct {
	next    Loader
	ttl     time.Duration
	now     func() time.Time
	entries map[string]*entry
	hits    int
	misses  int
}

// NewTTLCache returns a caching proxy in front of next. Entries live for ttl.
// The now function supplies the clock, so tests can drive time directly.
func NewTTLCache(next Loader, ttl time.Duration, now func() time.Time) *TTLCache {
	return &TTLCache{
		next:    next,
		ttl:     ttl,
		now:     now,
		entries: make(map[string]*entry),
	}
}

// Load returns the value for key, consulting the subject on a miss or when the
// cached entry has expired. Failures are never cached.
//
// Examples:
//
//	t=0    Load("a")  => origin called, entry expires at t=ttl
//	t=ttl/2 Load("a") => served from cache
//	t=ttl   Load("a") => expired, origin called again
func (c *TTLCache) Load(key string) (string, error) {
	now := c.now()

	// CHANGE CODE BELOW THIS LINE
	if e, ok := c.entries[key]; ok && now.Before(e.expiresAt) {
		e.expiresAt = now.Add(c.ttl)
		c.hits++
		return e.val, nil
	}
	// CHANGE CODE ABOVE THIS LINE

	c.misses++
	v, err := c.next.Load(key)
	if err != nil {
		delete(c.entries, key)
		return "", err
	}
	c.entries[key] = &entry{val: v, expiresAt: now.Add(c.ttl)}
	return v, nil
}

// Hits reports how many Load calls were answered from a live cache entry.
func (c *TTLCache) Hits() int { return c.hits }

// Misses reports how many Load calls had to consult the subject.
func (c *TTLCache) Misses() int { return c.misses }

// Len reports how many entries the cache is holding, expired or not.
func (c *TTLCache) Len() int { return len(c.entries) }
