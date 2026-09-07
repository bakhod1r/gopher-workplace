# A Client That Forgot the Caller

## Intuition

`context.Background()` is not a neutral default — it is a promise that this work belongs to nobody and ends never. Handed to a downstream client, it strips the deadline and the cancellation the caller was relying on, and the request keeps going long after the page it served is gone.

## Approach

1. Pass the method's own `ctx` to `c.fetch`.
2. Let the client's own `ctx.Err()` check stop the loop at the first call after cancellation.
3. Return the documents gathered so far together with the error.
4. Keep `context.Background()` for the top of a `main` or a test, not for a request path.

## Solution

```go
// Package invoicefetch — Gopher Workplace challenge.
package invoicefetch

import "context"

// FetchInvoice downloads the rendered PDF for one invoice from the billing
// service.
type FetchInvoice func(ctx context.Context, id string) (string, error)

// InvoiceClient downloads invoice PDFs for a customer's billing page.
type InvoiceClient struct {
	fetch FetchInvoice
}

// NewInvoiceClient builds a client over the billing service call.
func NewInvoiceClient(fetch FetchInvoice) *InvoiceClient {
	return &InvoiceClient{fetch: fetch}
}

// FetchAll downloads the listed invoices in order and returns the documents it
// managed to fetch. Every call must run under the caller's context: the billing
// page is rendered inside a request with a deadline, and abandoning the page has
// to stop the downloads.
//
// Examples:
//
//	FetchAll(ctx, 3 ids)            => 3 documents, nil
//	FetchAll(cancelled ctx, 3 ids)  => no documents, context.Canceled
//	FetchAll(ctx, id 1 missing)     => 1 document, errInvoiceMissing
func (c *InvoiceClient) FetchAll(ctx context.Context, ids []string) ([]string, error) {
	docs := make([]string, 0, len(ids))
	for _, id := range ids {
		doc, err := c.fetch(ctx, id)
		if err != nil {
			return docs, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}
```

## Walkthrough

- `page_already_closed` passes a cancelled context. The client checks `ctx.Err()` first, so it must fail on the very first id.
- With the defect it is handed `context.Background()`, which is never cancelled: all three PDFs are fetched and the call returns `3, nil`.
- The test catches it twice over — on the error and on the call count.
- `customer_navigates_away` shows the mid-loop case: the cancel lands after the first fetch, so exactly two calls happen and one document is returned.

## Pitfalls

- The defect: `c.fetch(context.Background(), id)` ignores the caller's context. Fix: pass `ctx`.
- `context.TODO()` as a placeholder that survives into production — it behaves exactly like `Background`.
- Storing a context in the client struct at construction time; contexts are per-call, not per-object.
- Returning `nil` documents on a mid-loop failure, throwing away PDFs already downloaded.
