// Package batchflush — Gopher Workplace challenge.
package batchflush

import "time"

// Flusher batches records for the writer, emitting a batch as soon as it holds
// size records or as soon as every has elapsed since the last flush — whichever
// comes first. The time bound is the latency guarantee the product promises:
// under steady traffic that never fills a batch, records must still leave
// within every.
//
// The stream closes after a final flush of whatever is buffered.
//
// Examples:
//
//	Flusher(steady(100), 1000, 20*time.Millisecond)  => several batches, not one
func Flusher(in <-chan int, size int, every time.Duration) <-chan []int {
	out := make(chan []int)

	go func() {
		defer close(out)

		batch := make([]int, 0, size)
		flush := func() {
			if len(batch) > 0 {
				out <- batch
				batch = make([]int, 0, size)
			}
		}

		// CHANGE CODE BELOW THIS LINE
		for {
			select {
			case v, ok := <-in:
				if !ok {
					flush()
					return
				}
				batch = append(batch, v)
				if len(batch) == size {
					flush()
				}
			case <-time.After(every):
				flush()
			}
		}
		// CHANGE CODE ABOVE THIS LINE
	}()

	return out
}
