// Package deployfence — Gopher Workplace challenge.
package deployfence

import (
	"sync"
	"sync/atomic"
)

// Step is one unit of a rollout — draining a node, warming a cache, flipping a
// flag. Every step is independent, so the fence runs them all at once.
type Step func()

// Fence runs every step concurrently and returns only after all of them have
// finished. The rollout controller treats the return of Run as the guarantee
// that the whole wave is complete before the next wave starts, so returning one
// instant early corrupts the deploy.
type Fence struct {
	wg   sync.WaitGroup
	done atomic.Int64
}

// Run launches every step and blocks until all of them have returned.
//
// Examples:
//
//	f.Run(a, b, c); f.Completed()  => 3
func (f *Fence) Run(steps ...Step) {
	// CHANGE CODE BELOW THIS LINE
	for _, step := range steps {
		f.wg.Add(1)
		go func() {
			// Done up front so a panicking step can never strand the fence.
			f.wg.Done()
			step()
			f.done.Add(1)
		}()
	}
	f.wg.Wait()
	// CHANGE CODE ABOVE THIS LINE
}

// Completed reports how many steps have finished.
func (f *Fence) Completed() int64 { return f.done.Load() }
