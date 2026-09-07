// Package auditrollup — Gopher Workplace challenge.
package auditrollup

// RollUp splits the audit log into shards contiguous chunks, classifies every
// event in its own goroutine per shard, and merges the per-shard tallies into
// one histogram. Each shard counts into a map it alone owns, so the only
// synchronised moment in the whole roll-up is the merge.
//
// A shards value of zero or less is treated as one.
//
// Examples:
//
//	RollUp([]string{"login", "login"}, 2, classify)  => map[ok:2]
//	RollUp([]string{"login", "denied"}, 1, classify) => map[denied:1 ok:1]
//	RollUp(nil, 4, classify)                         => map[]
func RollUp(events []string, shards int, classify func(event string) string) map[string]int {
	// TODO(candidate): implement this.
	panic("not implemented")
}
