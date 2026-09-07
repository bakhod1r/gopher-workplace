// Package auditexporter — Gopher Workplace challenge.
package auditexporter

import "sync"

// ExportAuditRows hands every item to export on its own goroutine and returns one
// error slot per item, in input order. It must not return until every item has
// been processed.
//
// Examples:
//
//	ExportAuditRows([]string{"a", "b"}, ok)    => [<nil> <nil>]
//	ExportAuditRows([]string{"a", "bad"}, f)   => [<nil> errRejected]
//	ExportAuditRows(nil, ok)                   => []
func ExportAuditRows(rows []string, export func(string) error) []error {
	errs := make([]error, len(rows))
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	run := func(i int, item string) {
		wg.Add(1)
		defer wg.Done()
		errs[i] = export(item)
	}

	for i, item := range rows {
		go run(i, item)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return errs
}
