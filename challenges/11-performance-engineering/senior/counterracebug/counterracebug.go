// Package counterracebug — Gopher Workplace challenge.
package counterracebug

import "sync"

// Counter tallies events from many goroutines.
type Counter struct {
	mu sync.Mutex
	n  int64
}

// Inc records one event.
//
// Examples:
//
//	c.Inc() called 100 times from 10 goroutines => c.Value() == 100
//
// CHANGE CODE BELOW THIS LINE
func (c Counter) Inc() {
	// CHANGE CODE ABOVE THIS LINE
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// Value reports the tally.
func (c *Counter) Value() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// CountAll runs one Inc per item, workers goroutines at a time, and returns the
// counter's value once every goroutine has finished.
func CountAll(items int, workers int) int64 {
	if workers < 1 {
		workers = 1
	}
	var c Counter
	var wg sync.WaitGroup
	ch := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range ch {
				c.Inc()
			}
		}()
	}
	for i := 0; i < items; i++ {
		ch <- struct{}{}
	}
	close(ch)
	wg.Wait()
	return c.Value()
}
