// Package hotselect — Gopher Workplace challenge.
package hotselect

import (
	"runtime"
	"sync/atomic"
)

// Follower tails a slow event stream and applies every event, stopping when the
// stream closes or when the supervisor cancels it. The stream is slow by
// nature — a few events per second on a quiet cluster — so the follower must
// spend that time parked, not spinning: this process also runs the write path,
// and a follower that burns a core steals it from user traffic.
type Follower struct {
	loops atomic.Int64
}

// Loops reports how many times the follower's receive loop has gone round. A
// parked follower wakes once per event; a spinning one wakes millions of times.
func (f *Follower) Loops() int64 { return f.loops.Load() }

// Follow consumes events until in closes or cancel fires, and returns how many
// events it applied.
//
// Examples:
//
//	f.Follow(closed(1,2,3), never)  => 3, with Loops() in single digits
func (f *Follower) Follow(in <-chan int, cancel <-chan struct{}) int {
	applied := 0
	for {
		f.loops.Add(1)
		// CHANGE CODE BELOW THIS LINE
		select {
		case v, ok := <-in:
			if !ok {
				return applied
			}
			_ = v
			applied++
		case <-cancel:
			return applied
		default:
			runtime.Gosched()
		}
		// CHANGE CODE ABOVE THIS LINE
	}
}
