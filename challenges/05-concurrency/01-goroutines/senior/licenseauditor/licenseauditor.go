// Package licenseauditor — Gopher Workplace challenge.
package licenseauditor

import "sync"

// AuditSeats hands every item to audit on its own goroutine and returns one
// error slot per item, in input order. It must not return until every item has
// been processed.
//
// Examples:
//
//	AuditSeats([]string{"a", "b"}, ok)    => [<nil> <nil>]
//	AuditSeats([]string{"a", "bad"}, f)   => [<nil> errRejected]
//	AuditSeats(nil, ok)                   => []
func AuditSeats(seats []string, audit func(string) error) []error {
	errs := make([]error, len(seats))
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	run := func(i int, item string) {
		wg.Add(1)
		defer wg.Done()
		errs[i] = audit(item)
	}

	for i, item := range seats {
		go run(i, item)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return errs
}
