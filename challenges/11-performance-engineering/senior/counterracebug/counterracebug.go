// Package counterracebug — Gopher Workplace challenge.
package counterracebug

import "sync"

// Counters is a set of named counters guarded by a mutex. Snapshot hands the
// caller a value it can read at leisure, while writers keep incrementing.
type Counters struct {
	mu sync.Mutex
	m  map[string]int
}

// New builds an empty counter set.
//
// Examples:
//
//	New().Snapshot() => map[string]int{}
func New() *Counters { return &Counters{m: make(map[string]int)} }

// Add increments a named counter.
//
// Examples:
//
//	c := New(); c.Add("hits", 2); c.Snapshot()["hits"] => 2
func (c *Counters) Add(name string, delta int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] += delta
}

// Snapshot returns the counters as they stand now. The result belongs to the
// caller: later writes must not be visible in it, and reading it must not
// touch the shared map.
//
// Examples:
//
//	New().Snapshot() => empty map
func (c *Counters) Snapshot() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	// CHANGE CODE BELOW THIS LINE
	return c.m
	// CHANGE CODE ABOVE THIS LINE
}

// Total sums a snapshot.
//
// Examples:
//
//	Total(map[string]int{"a": 1, "b": 2}) => 3
func Total(snap map[string]int) int {
	sum := 0
	for _, v := range snap {
		sum += v
	}
	return sum
}

// AddConcurrently runs workers goroutines, each adding 1 to name per times.
//
// Examples:
//
//	AddConcurrently(4, "hits", 10) => 40
func AddConcurrently(workers int, name string, per int) int {
	c := New()
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < per; j++ {
				c.Add(name, 1)
			}
		}()
	}
	wg.Wait()
	return c.Snapshot()[name]
}
