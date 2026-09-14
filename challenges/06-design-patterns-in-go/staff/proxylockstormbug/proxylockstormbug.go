// Package proxylockstormbug — Gopher Workplace challenge.
package proxylockstormbug

import (
	"slices"
	"sync"
	"sync/atomic"
)

// Cache is a read-mostly caching proxy holding rendered blobs.
//
// The traffic shape is the whole design: reads outnumber writes by many orders
// of magnitude and arrive from every request-serving goroutine in the process,
// while writes trickle in from a single background refresher. A read copies the
// stored blob before returning it, so callers can never observe a later write
// tearing the bytes underneath them — which means the copy has to happen while
// the entry is still protected.
//
// Reads do not mutate the map, and they must not exclude each other: on a
// machine with N cores, N goroutines reading should be inside the read path at
// the same time. Only a write needs the map to itself.
type Cache struct {
	mu      sync.RWMutex
	entries map[string][]byte

	reads  atomic.Int64
	writes atomic.Int64

	// inRead counts the goroutines currently inside the read path and peak
	// records the highest value inRead has ever reached. This is the gauge the
	// service exports as cache_readers_in_flight: on a healthy read-mostly cache
	// it tracks the number of busy cores, and a peak pinned at 1 under load is
	// the signature of a read path that has quietly become exclusive.
	inRead atomic.Int64
	peak   atomic.Int64
}

// NewCache returns an empty cache.
func NewCache() *Cache {
	return &Cache{entries: make(map[string][]byte)}
}

// Set stores a copy of val under key, replacing any previous value. Writes are
// rare and exclusive: a write must not overlap any other operation.
//
// Example:
//
//	c.Set("a", []byte("hello"))
func (c *Cache) Set(key string, val []byte) {
	stored := make([]byte, len(val))
	copy(stored, val)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.writes.Add(1)
	c.entries[key] = stored
}

// Get returns a copy of the value stored under key, and reports whether the key
// was present. The returned slice belongs to the caller: a later Set of the same
// key does not change it.
//
// Get is the hot path. It is called from every request-serving goroutine in the
// process, and concurrent Gets must be able to run at the same time.
//
// Examples:
//
//	c.Set("a", []byte("hello"))
//	c.Get("a")    => []byte("hello"), true
//	c.Get("nope") => nil, false
func (c *Cache) Get(key string) ([]byte, bool) {
	// CHANGE CODE BELOW THIS LINE
	c.mu.Lock()
	defer c.mu.Unlock()
	// CHANGE CODE ABOVE THIS LINE

	c.enter()
	defer c.leave()

	c.reads.Add(1)

	v, ok := c.entries[key]
	if !ok {
		return nil, false
	}

	out := make([]byte, len(v))
	copy(out, v)
	return out, true
}

// enter records that this goroutine is inside the read path, updating the peak.
func (c *Cache) enter() {
	n := c.inRead.Add(1)
	for {
		p := c.peak.Load()
		if n <= p || c.peak.CompareAndSwap(p, n) {
			return
		}
	}
}

// leave records that this goroutine has left the read path.
func (c *Cache) leave() { c.inRead.Add(-1) }

// Len reports how many entries the cache holds.
func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

// Keys returns the cached keys in sorted order.
func (c *Cache) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	keys := make([]string, 0, len(c.entries))
	for k := range c.entries {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Reads reports how many Get calls the cache has served.
func (c *Cache) Reads() int64 { return c.reads.Load() }

// Writes reports how many Set calls the cache has served.
func (c *Cache) Writes() int64 { return c.writes.Load() }

// PeakConcurrentReads reports the largest number of goroutines that have been
// inside the read path at the same time.
func (c *Cache) PeakConcurrentReads() int64 { return c.peak.Load() }
