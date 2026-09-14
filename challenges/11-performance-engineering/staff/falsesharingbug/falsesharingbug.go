// Package falsesharingbug — Gopher Workplace challenge.
package falsesharingbug

import "sync"

// CacheLine is the size the per-worker counters are spaced by, so two workers
// never write into the same line.
const CacheLine = 64

// Counters holds one counter per worker in a flat array. Workers write to
// their own slot constantly, so the slots must not share a cache line: two
// cores writing one line ping-pong its ownership between them and the counters
// run several times slower than independent ones.
type Counters struct {
	slots  []int64
	stride int
	n      int
}

// NewCounters returns counters for n workers.
func NewCounters(n int) *Counters {
	if n < 1 {
		n = 1
	}
	// CHANGE CODE BELOW THIS LINE
	stride := 1
	// CHANGE CODE ABOVE THIS LINE
	return &Counters{slots: make([]int64, n*stride), stride: stride, n: n}
}

// Stride reports how many int64 slots separate two workers' counters.
func (c *Counters) Stride() int { return c.stride }

// Inc adds one to worker i's counter.
func (c *Counters) Inc(i int) { c.slots[i*c.stride]++ }

// Get reports worker i's counter.
func (c *Counters) Get(i int) int64 { return c.slots[i*c.stride] }

// Total sums every worker's counter.
func (c *Counters) Total() int64 {
	var sum int64
	for i := 0; i < c.n; i++ {
		sum += c.Get(i)
	}
	return sum
}

// CountAll runs workers goroutines, each incrementing its own counter perWorker
// times, and returns the total.
func CountAll(workers, perWorker int) int64 {
	c := NewCounters(workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				c.Inc(w)
			}
		}(w)
	}
	wg.Wait()
	return c.Total()
}
