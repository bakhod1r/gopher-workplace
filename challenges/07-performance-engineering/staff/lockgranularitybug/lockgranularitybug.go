// Package lockgranularitybug — Gopher Workplace challenge.
package lockgranularitybug

import "sync"

// Cache memoises the result of an expensive, side-effect-free computation.
//
// The lock protects the map and nothing else: computing a value touches no
// shared state, so it must not be done while other callers are shut out.
type Cache struct {
	mu      sync.Mutex
	data    map[string]int
	compute func(string) int
	misses  int
}

// NewCache builds a cache that fills misses with compute.
//
// Examples:
//
//	NewCache(func(k string) int { return len(k) }).Len() => 0
func NewCache(compute func(string) int) *Cache {
	return &Cache{data: make(map[string]int), compute: compute}
}

// Get returns the cached value for key, computing and storing it on a miss.
//
// Examples:
//
//	c := NewCache(func(k string) int { return len(k) }); c.Get("abcd")  => 4
//	c := NewCache(func(k string) int { return len(k) }); c.Get("x"); c.Get("x"); c.Misses() => 1
//	c := NewCache(func(k string) int { return len(k) }); c.Get("x"); c.Len() => 1
func (c *Cache) Get(key string) int {
	c.mu.Lock()
	if v, ok := c.data[key]; ok {
		c.mu.Unlock()
		return v
	}
	c.misses++
	// CHANGE CODE BELOW THIS LINE
	v := c.compute(key)
	c.data[key] = v
	c.mu.Unlock()
	// CHANGE CODE ABOVE THIS LINE
	return v
}

// GetAll returns the values for every key in keys, in order.
//
// Examples:
//
//	c := NewCache(func(k string) int { return len(k) }); c.GetAll([]string{"a", "bb"}) => [1 2]
func (c *Cache) GetAll(keys []string) []int {
	out := make([]int, 0, len(keys))
	for _, k := range keys {
		out = append(out, c.Get(k))
	}
	return out
}

// Peek reports the cached value for key and whether it is present, without
// computing anything.
func (c *Cache) Peek(key string) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.data[key]
	return v, ok
}

// Len reports how many entries the cache holds.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.data)
}

// Misses reports how many times Get had to reach for compute.
func (c *Cache) Misses() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.misses
}
