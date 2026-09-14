// Package poolresults — Gopher Workplace challenge.
package poolresults

import "sync"

// Run processes every job through workers goroutines and returns a channel of
// results. The channel is closed once every result has been sent, which is what
// tells the consumer the batch is complete.
//
// Closing it while workers are still running is worse than a deadlock: the
// consumer's `for range` ends early, the batch is reported as finished, and the
// results that arrive afterwards land on a closed channel.
//
// Examples:
//
//	Run(4, []int{1, 2, 3}, double)  => 2, 4, 6 in some order, then close
func Run(workers int, jobs []int, do func(job int) int) <-chan int {
	in := make(chan int)
	out := make(chan int)

	go func() {
		defer close(in)
		for _, job := range jobs {
			in <- job
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range in {
				out <- do(job)
			}
		}()
	}

	// CHANGE CODE BELOW THIS LINE
	// Wait for the workers, then close the results.
	wg.Wait()
	close(out)
	// CHANGE CODE ABOVE THIS LINE

	return out
}
