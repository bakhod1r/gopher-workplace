// Package configreloader — Gopher Workplace challenge.
package configreloader

import "sync"

// ReloadConfigs fans every item out to its own goroutine and returns one error slot
// per item, in input order. The slice it returns must be complete: no goroutine
// may still be writing into it.
//
// Examples:
//
//	ReloadConfigs([]string{"a", "b"}, ok)   => [<nil> <nil>]
//	ReloadConfigs([]string{"bad"}, f)       => [errFailed]
//	ReloadConfigs(nil, ok)                  => []
func ReloadConfigs(configs []string, reload func(string) error) []error {
	errs := make([]error, len(configs))
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	wg.Wait()

	for i, item := range configs {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			errs[i] = reload(item)
		}(i, item)
	}
	// CHANGE CODE ABOVE THIS LINE

	return errs
}
