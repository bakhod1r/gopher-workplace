// Package lockgranularitybug — Gopher Workplace challenge.
package lockgranularitybug

import "sync"

// Cache stores rendered values, filling misses by calling a slow loader. The
// lock exists to protect the map. Loading is slow and touches nothing shared,
// so several misses must be able to load at the same time.
type Cache struct {
	mu     sync.Mutex
	data   map[string]int
	loader func(string) int
}

// NewCache returns a Cache backed by loader.
func NewCache(loader func(string) int) *Cache {
	return &Cache{data: make(map[string]int), loader: loader}
}

// Get returns the cached value for k, loading it on a miss. Two goroutines
// missing on different keys must be able to load concurrently.
//
// Examples:
//
//	two misses on different keys load at the same time
func (c *Cache) Get(k string) int {
	c.mu.Lock()
	v, ok := c.data[k]
	if ok {
		c.mu.Unlock()
		return v
	}
	// CHANGE CODE BELOW THIS LINE
	v = c.loader(k)
	c.data[k] = v
	c.mu.Unlock()
	return v
	// CHANGE CODE ABOVE THIS LINE
}

// Len reports how many entries are cached.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.data)
}
