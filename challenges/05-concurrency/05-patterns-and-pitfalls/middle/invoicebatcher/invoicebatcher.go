// Package invoicebatcher — Gopher Workplace challenge.
package invoicebatcher

import "context"

// Invoice is one billing document waiting to be posted to the ledger.
type Invoice struct {
	ID    string
	Cents int
}

// PostBatches cuts the invoice run into batches of at most size, posts every
// batch concurrently, and returns the posted receipt IDs flattened back into
// the original invoice order.
//
// The batches share one cancellable context: the first batch the ledger
// rejects cancels it, so the remaining batches stop instead of writing rows
// that will have to be reversed. A size of zero or less means one batch.
//
// It returns ctx.Err() if the caller's context is already finished, the first
// post error if any batch was rejected, or the ordered receipt IDs.
//
// Examples:
//
//	PostBatches(live ctx, 5 invoices, 2, post)      => 5 receipt IDs in order
//	PostBatches(live ctx, invoices with "bad", 2, post) => errPost
//	PostBatches(cancelled ctx, 3 invoices, 2, post) => context.Canceled
func PostBatches(ctx context.Context, invoices []Invoice, size int, post func(context.Context, []Invoice) ([]string, error)) ([]string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
