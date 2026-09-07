// Package invoicemailer — Gopher Workplace challenge.
package invoicemailer

import "sync"

// MailInvoices runs mail over every item concurrently and returns the counts in
// input order. The caller owns the returned slice, so it is copied out of the
// shared buffer the goroutines write into — but only once they are all done.
//
// Examples:
//
//	MailInvoices([]string{"aa", "b"}, length) => [2 1]
//	MailInvoices([]string{"x"}, length)       => [1]
//	MailInvoices(nil, length)                 => []
func MailInvoices(invoices []string, mail func(string) int) []int {
	counts := make([]int, len(invoices))
	var wg sync.WaitGroup

	for i, item := range invoices {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			counts[i] = mail(item)
		}(i, item)
	}

	// CHANGE CODE BELOW THIS LINE
	snapshot := append([]int(nil), counts...)
	wg.Wait()
	// CHANGE CODE ABOVE THIS LINE

	return snapshot
}
