// Package atomicreadmodifybug — Gopher Workplace challenge.
package atomicreadmodifybug

import (
	"sync"
	"sync/atomic"
)

// Counter is a lock-free request counter shared by every worker goroutine.
type Counter struct {
	n atomic.Int64
}

// Inc adds one. Every increment must survive, however many goroutines call it
// at the same time.
//
// Examples:
//
//	c := &Counter{}; c.Inc(); c.Load() => 1
func (c *Counter) Inc() {
	// CHANGE CODE BELOW THIS LINE
	c.n.Store(c.n.Load() + 1)
	// CHANGE CODE ABOVE THIS LINE
}

// Load reads the current value.
func (c *Counter) Load() int64 { return c.n.Load() }

// CountConcurrently runs workers goroutines, each calling Inc per times, and
// returns the final value.
//
// Examples:
//
//	CountConcurrently(4, 10) => 40
func CountConcurrently(workers, per int) int64 {
	c := &Counter{}
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < per; j++ {
				c.Inc()
			}
		}()
	}
	wg.Wait()
	return c.Load()
}
