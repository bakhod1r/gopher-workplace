// Package sessioncleanup — Gopher Workplace challenge.
package sessioncleanup

import "context"

// CleanupReport is the result of one expiry sweep.
type CleanupReport struct {
	Scanned int
	Deleted []string
}

// SweepSessions chains two worker pools: scanners walk the session shards and
// emit the expired session IDs, and deleters remove them. The stages are
// joined by one channel, so deleting starts while later shards are still being
// scanned instead of waiting for the whole scan to finish.
//
// The deleted IDs come back sorted. The first scan or delete error cancels
// both pools and is returned with a zero report. A pool size below 1 means 1.
//
// Examples:
//
//	SweepSessions(live ctx, ["s1"], 2, 2, scan, del)      => {2 [s1/a s1/b]}
//	SweepSessions(live ctx, ["bad-s"], 2, 2, scan, del)   => errScan
//	SweepSessions(cancelled ctx, ["s1"], 2, 2, scan, del) => context.Canceled
func SweepSessions(ctx context.Context, shards []string, scanners, deleters int, scan func(context.Context, string) ([]string, error), del func(context.Context, string) error) (CleanupReport, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
