// Package hitcounter — Gopher Workplace challenge.
package hitcounter

import (
	"sort"
	"sync"
	"sync/atomic"
)

// Counter tallies cache hits per key. The key set is large and mostly stable
// while the tallies are extremely hot, which is the shape sync.Map is built
// for: the map itself is only written when a new key appears.
type Counter struct {
	m sync.Map // key string -> *atomic.Int64
}

// NewCounter returns an empty counter.
func NewCounter() *Counter {
	return &Counter{}
}

// Hit records one hit against a key.
//
// Examples:
//
//	c.Hit("/api"); c.Count("/api")  => 1
func (c *Counter) Hit(key string) {
	// CHANGE CODE BELOW THIS LINE
	var n int64
	if v, ok := c.m.Load(key); ok {
		n = v.(*atomic.Int64).Load()
	}
	box := new(atomic.Int64)
	box.Store(n + 1)
	c.m.Store(key, box)
	// CHANGE CODE ABOVE THIS LINE
}

// Count returns the tally for a key.
//
// Examples:
//
//	c.Count("/missing")  => 0
func (c *Counter) Count(key string) int64 {
	v, ok := c.m.Load(key)
	if !ok {
		return 0
	}
	return v.(*atomic.Int64).Load()
}

// Keys returns every key that has been hit, sorted.
func (c *Counter) Keys() []string {
	out := []string{}
	c.m.Range(func(k, _ any) bool {
		out = append(out, k.(string))
		return true
	})
	sort.Strings(out)
	return out
}

// Total returns the sum of every tally.
func (c *Counter) Total() int64 {
	var total int64
	c.m.Range(func(_, v any) bool {
		total += v.(*atomic.Int64).Load()
		return true
	})
	return total
}
