// Package receiptmailer — Gopher Workplace challenge.
package receiptmailer

// MailReceipts mails the receipt for every order concurrently and reports the
// partial failure as one joined error whose parts appear in input order, so the
// nightly report reads the same way as the order book. It returns nil only when
// every receipt was accepted; every order is attempted regardless of earlier
// failures.
//
// Examples:
//
//	MailReceipts([]string{"ord-1", "ord-2"}, mail)  => <nil>
//	MailReceipts([]string{"ord-bad"}, mail)         => errBounced
//	MailReceipts(nil, mail)                         => <nil>
func MailReceipts(orders []string, mail func(order string) error) error {
	// TODO(candidate): implement this.
	panic("not implemented")
}
