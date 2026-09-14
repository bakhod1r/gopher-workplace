// Package donereturn — Gopher Workplace challenge.
package donereturn

import "context"

// Worker drains jobs and applies do to each, and returns how many it processed.
// It stops when the job stream closes or when the context ends, whichever comes
// first — a cancelled worker must stop taking new work *and* hand its slot back
// to the pool.
//
// Examples:
//
//	Worker(ctx, closed stream of 3 jobs, do)  => 3
//	cancel() with jobs still queued           => returns promptly
func Worker(ctx context.Context, jobs <-chan int, do func(job int)) int {
	processed := 0

	for {
		// CHANGE CODE BELOW THIS LINE
		select {
		case <-ctx.Done():
			// The worker is cancelled: stop taking new work.

		case job, ok := <-jobs:
			if !ok {
				return processed
			}
			do(job)
			processed++
		}
		// CHANGE CODE ABOVE THIS LINE
	}
}
