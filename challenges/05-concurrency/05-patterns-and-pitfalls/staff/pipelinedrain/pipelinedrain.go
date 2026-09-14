// Package pipelinedrain — Gopher Workplace challenge.
package pipelinedrain

import "context"

// Filter is one stage of the import pipeline: it forwards the records that pass
// keep and stops when the input is exhausted or the import is cancelled.
//
// The stage upstream of this one is a file reader written years ago. It knows
// nothing about contexts: it sends every record it reads and closes its channel
// when the file ends, and that is the only way it ever finishes. So a cancelled
// stage cannot simply walk away — it has to consume what is left, or the reader
// is parked on a send for the lifetime of the process, holding the open file
// with it.
//
// Examples:
//
//	cancel() mid-import  => Filter returns and the reader still finishes
func Filter(ctx context.Context, in <-chan int, keep func(record int) bool) <-chan int {
	out := make(chan int)

	// CHANGE CODE BELOW THIS LINE
	// stop runs when the import is cancelled, before the stage returns.
	stop := func(in <-chan int) {}
	// CHANGE CODE ABOVE THIS LINE

	go func() {
		defer close(out)

		for {
			select {
			case record, ok := <-in:
				if !ok {
					return
				}
				if !keep(record) {
					continue
				}
				select {
				case out <- record:
				case <-ctx.Done():
					stop(in)
					return
				}
			case <-ctx.Done():
				stop(in)
				return
			}
		}
	}()

	return out
}
