// Package mergeerrors — Gopher Workplace challenge.
package mergeerrors

import (
	"errors"
	"sync"
)

// RunAll runs one task per shard and reports what went wrong.
//
// A fan-out failure is rarely one failure: a bad deploy fails every shard, a
// quota breach fails a subset, and a single shard timing out fails exactly one.
// The on-call engineer needs to tell those apart, and the alert router matches
// on error identity — so *every* failure has to survive into the returned error,
// not just whichever goroutine finished last.
//
// Examples:
//
//	shards 1 and 3 fail  => the result matches both, via errors.Is
func RunAll(shards int, task func(shard int) error) error {
	errs := make([]error, shards)

	var wg sync.WaitGroup
	for shard := 0; shard < shards; shard++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[shard] = task(shard)
		}()
	}
	wg.Wait()

	// CHANGE CODE BELOW THIS LINE
	var last error
	for _, err := range errs {
		if err != nil {
			last = err
		}
	}
	return last
	// CHANGE CODE ABOVE THIS LINE
}

// unused keeps errors imported for the fix.
var _ = errors.Join
