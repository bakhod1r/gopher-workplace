// Package cachestalebug — Gopher Workplace challenge.
package cachestalebug

// Cache is a bounded insertion-order cache: once it holds limit entries, the
// oldest inserted key is evicted to make room for a new one.
type Cache struct {
	m     map[string]int
	order []string
	limit int
}

// New builds a cache holding at most limit entries.
//
// Examples:
//
//	New(2).Len() => 0
func New(limit int) *Cache {
	if limit < 1 {
		limit = 1
	}
	return &Cache{m: make(map[string]int), order: make([]string, 0, limit), limit: limit}
}

// Put stores a value, evicting the oldest entry when the cache is over limit.
// Overwriting an existing key does not change its position in the order.
//
// Examples:
//
//	c := New(2); c.Put("a", 1); c.Put("b", 2); c.Put("c", 3); c.Len() => 2
func (c *Cache) Put(k string, v int) {
	if _, ok := c.m[k]; !ok {
		c.order = append(c.order, k)
	}
	c.m[k] = v
	if len(c.order) > c.limit {
		oldest := c.order[0]
		c.order = c.order[1:]
		// CHANGE CODE BELOW THIS LINE
		_ = oldest
		// CHANGE CODE ABOVE THIS LINE
	}
}

// Get returns the cached value and whether it is present.
//
// Examples:
//
//	New(2).Get("a") => 0, false
func (c *Cache) Get(k string) (int, bool) {
	v, ok := c.m[k]
	return v, ok
}

// Len reports how many entries the cache holds.
func (c *Cache) Len() int { return len(c.m) }

// Keys returns the live keys in insertion order.
//
// Examples:
//
//	New(2).Keys() => []string{}
func (c *Cache) Keys() []string {
	return append([]string(nil), c.order...)
}
