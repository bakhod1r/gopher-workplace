// Package indexcompactor — Gopher Workplace challenge.
package indexcompactor

import "sync"

// CompactSegments hands every item to compact on its own goroutine and returns one
// error slot per item, in input order. A single misbehaving item must not take
// the process down: a panic inside compact is reported as that item's error.
//
// Examples:
//
//	CompactSegments([]string{"a", "b"}, ok)      => [<nil> <nil>]
//	CompactSegments([]string{"bad"}, f)          => [errFailed]
//	CompactSegments([]string{"boom"}, panicking) => [error containing "panicked"]
func CompactSegments(segments []string, compact func(string) error) []error {
	errs := make([]error, len(segments))
	var wg sync.WaitGroup

	for i, item := range segments {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			errs[i] = compact(item)
			// CHANGE CODE ABOVE THIS LINE
		}(i, item)
	}

	wg.Wait()
	return errs
}
