// Package snapshotquorum — Gopher Workplace challenge.
package snapshotquorum

// DivergedSnapshots reads every snapshot from every replica — one goroutine per
// snapshot, one nested goroutine per replica — and returns the snapshots whose
// replicas did not all report the same checksum, sorted. A replicas count of
// one always agrees with itself; zero or less reads nothing.
//
// Examples:
//
//	DivergedSnapshots([]string{"snap-1"}, 3, read)   => []
//	DivergedSnapshots([]string{"torn"}, 3, read)     => ["torn"]
//	DivergedSnapshots(nil, 3, read)                  => []
func DivergedSnapshots(snapshots []string, replicas int, read func(snapshot string, replica int) string) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
