// Package alertdispatcher — Gopher Workplace challenge.
package alertdispatcher

import "sync"

// DispatchAlerts hands every item to notify on its own goroutine and returns one
// error slot per item, in input order. A single misbehaving item must not take
// the process down: a panic inside notify is reported as that item's error.
//
// Examples:
//
//	DispatchAlerts([]string{"a", "b"}, ok)      => [<nil> <nil>]
//	DispatchAlerts([]string{"bad"}, f)          => [errFailed]
//	DispatchAlerts([]string{"boom"}, panicking) => [error containing "panicked"]
func DispatchAlerts(alerts []string, notify func(string) error) []error {
	errs := make([]error, len(alerts))
	var wg sync.WaitGroup

	for i, item := range alerts {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			errs[i] = notify(item)
			// CHANGE CODE ABOVE THIS LINE
		}(i, item)
	}

	wg.Wait()
	return errs
}
