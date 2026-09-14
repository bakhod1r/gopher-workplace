// Package batchreceiver — Gopher Workplace challenge.
package batchreceiver

// SettleBatch settles every payment in a batch concurrently — one goroutine
// per payment — and collects the settlement references. References come back
// sorted by the payment index, so the settlement file is reproducible.
//
// Examples:
//
//	payments p1,p2 settle=upper => [P1 P2]
//	payments p1    settle=upper => [P1]
//	payments (none)             => nil
func SettleBatch(payments []string, settle func(payment string) string) []string {
	if len(payments) == 0 {
		return nil
	}

	type result struct {
		index int
		ref   string
	}

	results := make(chan result, len(payments))
	for i, payment := range payments {
		go func(i int, payment string) {
			results <- result{index: i, ref: settle(payment)}
		}(i, payment)
	}

	refs := make([]string, len(payments))
	// CHANGE CODE BELOW THIS LINE
	for i := 1; i < len(payments); i++ {
		// CHANGE CODE ABOVE THIS LINE
		r := <-results
		refs[r.index] = r.ref
	}

	return refs
}
