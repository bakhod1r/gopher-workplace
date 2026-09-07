// Package idlewatchdog — Gopher Workplace challenge.
package idlewatchdog

import "time"

// WatchQueue consumes jobs until the producer closes the queue or falls silent
// for longer than idle. The idle budget restarts after every job, so a busy
// queue is never cut off. It reports the jobs it consumed and whether it gave
// up on an idle queue. An idle of zero or less disables the watchdog: the
// consumer then waits for the close, however long that takes.
//
// Examples:
//
//	jobs: a,b then closed, idle 1s   => [a b], false
//	jobs: silent and open, idle 50ms => nil,   true
//	jobs: a,b then closed, idle 0    => [a b], false
func WatchQueue(jobs <-chan string, idle time.Duration) (processed []string, timedOut bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
