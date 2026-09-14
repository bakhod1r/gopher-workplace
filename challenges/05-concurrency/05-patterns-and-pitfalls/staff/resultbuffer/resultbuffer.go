// Package resultbuffer — Gopher Workplace challenge.
package resultbuffer

import "errors"

// ErrRejected is returned when a probe rejects the batch outright.
var ErrRejected = errors.New("resultbuffer: shard rejected the batch")

// Probe queries one shard.
type Probe func(shard int) (int, error)

// First runs a probe against every shard concurrently and returns the first
// answer to arrive, discarding the rest — the shards are replicas, so any
// answer will do and the fastest one is the point.
//
// The slower probes are abandoned: nobody will ever read their answers. Those
// goroutines still have to finish and exit, because this runs on every request
// and a goroutine left parked per request is a leak measured in thousands per
// minute.
//
// Examples:
//
//	First(8, probe)  => the first answer, with every other probe released
func First(shards int, probe Probe) (int, error) {
	type result struct {
		val int
		err error
	}

	// CHANGE CODE BELOW THIS LINE
	results := make(chan result)
	// CHANGE CODE ABOVE THIS LINE

	for shard := 0; shard < shards; shard++ {
		go func() {
			val, err := probe(shard)
			results <- result{val, err}
		}()
	}

	first := <-results
	return first.val, first.err
}
