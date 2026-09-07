// Package presencesweeper — Gopher Workplace challenge.
package presencesweeper

import "time"

// SweepPresence batches chat room joins into per-tick snapshots: every tick
// publishes the users who joined since the previous tick, in join order. Ticks
// with no joins publish nothing. When joins closes, a final snapshot carries
// whatever is still pending. A nil ticks channel disables sweeping, so the run
// produces at most one snapshot at the end.
//
// Examples:
//
//	joins a,b tick joins c tick => [[a b] [c]]
//	joins a tick tick           => [[a]]
//	joins a,b (no ticks at all) => [[a b]]
func SweepPresence(joins <-chan string, ticks <-chan time.Time) [][]string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
