// Package ledgerreconcile — Gopher Workplace challenge.
package ledgerreconcile

// ReconcileFeeds fans the bank statement feed and the internal book feed into
// one reconciliation pass and reports the transaction IDs that appear in both,
// sorted and without duplicates. Both feeds are consumed concurrently, so a
// slow bank feed never stops the book feed from streaming. IDs seen on only
// one side are unmatched and left out.
//
// Examples:
//
//	bank: t1,t2 book: t2,t3 => [t2]
//	bank: t1    book: t1    => [t1]
//	bank: t1    book: t2    => nil
func ReconcileFeeds(bank, book <-chan string) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
