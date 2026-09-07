// Package streamcancel — Gopher Workplace challenge.
package streamcancel

// FirstRejected scans an upload's rows in the background and returns the first
// row the validator rejects, stopping the scan as soon as it has an answer.
// The scanning goroutine watches the cancel channel so it can retire when the
// caller has finished with it.
//
// Examples:
//
//	rows ok1,bad1,bad2 => "bad1", true
//	rows ok1,ok2       => "", false
//	rows (none)        => "", false
func FirstRejected(rows []string, valid func(row string) bool) (string, bool) {
	rejected := make(chan string)
	cancel := make(chan struct{})

	go func() {
		defer close(rejected)

		for _, row := range rows {
			if valid(row) {
				continue
			}
			select {
			case rejected <- row:
			case <-cancel:
				return
			}
		}
	}()

	row, ok := <-rejected

	// CHANGE CODE BELOW THIS LINE
	// CHANGE CODE ABOVE THIS LINE

	return row, ok
}
