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
		// CHANGE CODE BELOW THIS LINE
		doc, err := c.fetch(context.Background(), id)
		// CHANGE CODE ABOVE THIS LINE
		if err != nil {
			return docs, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}
