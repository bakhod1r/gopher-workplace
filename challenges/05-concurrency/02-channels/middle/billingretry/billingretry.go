// Package billingretry — Gopher Workplace challenge.
package billingretry

// RetryInvoices charges every invoice, re-queueing the ones the processor
// declines until they succeed or run out of attempts. Work is held in a
// retry queue, so a declined invoice goes to the back of the line rather than
// being hammered immediately. attempt counts from 1. maxAttempts of zero or
// less means one attempt. Both result slices are in completion order and are
// nil when empty.
//
// Examples:
//
//	invoices inv1,inv2, maxAttempts 2, inv1 declines once => paid [inv2 inv1], failed nil
//	invoices inv1,       maxAttempts 2, always declines    => paid nil,        failed [inv1]
//	invoices (none),     maxAttempts 3                     => paid nil,        failed nil
func RetryInvoices(invoices []string, maxAttempts int, charge func(invoice string, attempt int) bool) (paid, failed []string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
