// Package fraudscanner — Gopher Workplace challenge.
package fraudscanner

// FlagSuspicious splits the transaction batch into shards contiguous chunks and
// scores each chunk in its own goroutine. It returns the amounts the model
// scored above zero, in the original batch order — each shard writes only into
// its own private result slice, and the caller concatenates them afterwards.
//
// A shards value of zero or less is treated as one.
//
// Examples:
//
//	FlagSuspicious([]int{10, 900, 20}, 2, score)  => [900]
//	FlagSuspicious([]int{10, 20}, 2, score)       => []
//	FlagSuspicious(nil, 4, score)                 => []
func FlagSuspicious(amounts []int, shards int, score func(amount int) int) []int {
	// TODO(candidate): implement this.
	panic("not implemented")
}
