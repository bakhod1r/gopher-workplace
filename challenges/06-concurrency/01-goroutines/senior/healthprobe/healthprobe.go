// Package healthprobe — Gopher Workplace challenge.
package healthprobe

import "sync"

// ProbeEndpoints fans every item out to its own goroutine and returns one error slot
// per item, in input order. The slice it returns must be complete: no goroutine
// may still be writing into it.
//
// Examples:
//
//	ProbeEndpoints([]string{"a", "b"}, ok)   => [<nil> <nil>]
//	ProbeEndpoints([]string{"bad"}, f)       => [errFailed]
//	ProbeEndpoints(nil, ok)                  => []
func ProbeEndpoints(endpoints []string, probe func(string) error) []error {
	errs := make([]error, len(endpoints))
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	wg.Wait()

	for i, item := range endpoints {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			errs[i] = probe(item)
		}(i, item)
	}
	// CHANGE CODE ABOVE THIS LINE

	return errs
}
