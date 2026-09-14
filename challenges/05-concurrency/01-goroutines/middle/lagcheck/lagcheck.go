// Package lagcheck — Gopher Workplace challenge.
package lagcheck

// WorstReplica samples the replication lag of every replica — one goroutine per
// replica, one nested goroutine per sample — and returns the replica with the
// highest sample it ever showed, together with that lag. Ties go to the
// lexicographically smallest replica name so the failover target is stable.
// An empty replica list, or a sample count of zero or less, returns "", 0.
//
// Examples:
//
//	WorstReplica([]string{"eu-1", "us-1"}, 3, sample)  => "us-1", 900
//	WorstReplica([]string{"eu-1"}, 3, sample)          => "eu-1", 40
//	WorstReplica(nil, 3, sample)                       => "", 0
func WorstReplica(replicas []string, samples int, sample func(replica string, i int) int) (string, int) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
