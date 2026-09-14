// Package stripedhashbug — Gopher Workplace challenge.
package stripedhashbug

import "sync"

// stripe is one independently locked shard of the counter table.
type stripe struct {
	mu     sync.Mutex
	counts map[string]int64
}

// Counters is a sharded counter table. Keys are spread across a fixed number
// of stripes so that concurrent writers to different keys almost never
// contend on the same mutex.
type Counters struct {
	stripes []*stripe
}

// New returns a table with n stripes. n must be positive.
//
// Examples:
//
//	New(8).Stripes() => 8
func New(n int) *Counters {
	if n < 1 {
		n = 1
	}
	c := &Counters{stripes: make([]*stripe, n)}
	for i := range c.stripes {
		c.stripes[i] = &stripe{counts: make(map[string]int64)}
	}
	return c
}

// Stripes reports how many shards the table has.
func (c *Counters) Stripes() int { return len(c.stripes) }

// hash32 is a 32-bit FNV-1a hash of the key, returned in a uint64.
//
// Examples:
//
//	hash32("") => 2166136261
func hash32(key string) uint64 {
	var h uint32 = 2166136261
	for i := 0; i < len(key); i++ {
		h ^= uint32(key[i])
		h *= 16777619
	}
	return uint64(h)
}

// indexOf reports which stripe a key belongs to. Every operation on that key
// must land on the same stripe, and different keys should spread evenly across
// all of them.
//
// Examples:
//
//	New(8).indexOf("a") == New(8).indexOf("a") => true
func (c *Counters) indexOf(key string) int {
	h := hash32(key)
	// CHANGE CODE BELOW THIS LINE
	return int((h >> 32) % uint64(len(c.stripes)))
	// CHANGE CODE ABOVE THIS LINE
}

// Add increments the counter for key by delta. It is safe for concurrent use.
//
// Examples:
//
//	c := New(8); c.Add("a", 2); c.Add("a", 3); c.Get("a") => 5
func (c *Counters) Add(key string, delta int64) {
	s := c.stripes[c.indexOf(key)]
	s.mu.Lock()
	s.counts[key] += delta
	s.mu.Unlock()
}

// Get returns the counter for key, or 0 if it was never incremented.
//
// Examples:
//
//	New(8).Get("missing") => 0
func (c *Counters) Get(key string) int64 {
	s := c.stripes[c.indexOf(key)]
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts[key]
}

// Total sums every counter in the table.
//
// Examples:
//
//	c := New(4); c.Add("a", 1); c.Add("b", 2); c.Total() => 3
func (c *Counters) Total() int64 {
	var total int64
	for _, s := range c.stripes {
		s.mu.Lock()
		for _, v := range s.counts {
			total += v
		}
		s.mu.Unlock()
	}
	return total
}

// Load reports how many distinct keys live on each stripe. An even table has
// roughly the same number everywhere; a table whose index function collapses
// puts everything on one stripe and serialises every writer behind one mutex.
//
// Examples:
//
//	c := New(4); c.Add("a", 1); sum of c.Load() => 1
func (c *Counters) Load() []int {
	out := make([]int, len(c.stripes))
	for i, s := range c.stripes {
		s.mu.Lock()
		out[i] = len(s.counts)
		s.mu.Unlock()
	}
	return out
}
