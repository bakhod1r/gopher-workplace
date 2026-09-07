// Package flagsyncer — Gopher Workplace challenge.
package flagsyncer

import "sync"

// SyncFlags fans every item out to its own goroutine and returns one error slot
// per item, in input order. The slice it returns must be complete: no goroutine
// may still be writing into it.
//
// Examples:
//
//	SyncFlags([]string{"a", "b"}, ok)   => [<nil> <nil>]
//	SyncFlags([]string{"bad"}, f)       => [errFailed]
//	SyncFlags(nil, ok)                  => []
func SyncFlags(flags []string, push func(string) error) []error {
	errs := make([]error, len(flags))
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	wg.Wait()

	for i, item := range flags {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			errs[i] = push(item)
		}(i, item)
	}
	// CHANGE CODE ABOVE THIS LINE

	return errs
}
