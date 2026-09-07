package invoicefetch

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errInvoiceMissing = errors.New("invoice not found")

func ids(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("inv-%d", i)
	}
	return out
}

func openPage() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func closedPage() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredPage() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

// billing models the billing service client: it reports its context error
// first, then fails on the id named in missing.
func billing(missing string, seen *[]string) FetchInvoice {
	return func(ctx context.Context, id string) (string, error) {
		*seen = append(*seen, id)
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if id == missing {
			return "", errInvoiceMissing
		}
		return "pdf:" + id, nil
	}
}

// leavingAfterFirst models the customer navigating away once the first PDF has
// arrived.
func leavingAfterFirst(leave context.CancelFunc, seen *[]string) FetchInvoice {
	return func(ctx context.Context, id string) (string, error) {
		*seen = append(*seen, id)
		if err := ctx.Err(); err != nil {
			return "", err
		}
		leave()
		return "pdf:" + id, nil
	}
}

func TestInvoiceClientFetchAll(t *testing.T) {
	cases := []struct {
		name      string
		page      func() (context.Context, context.CancelFunc)
		ids       []string
		missing   string
		leaving   bool
		wantDocs  int
		wantErr   error
		wantCalls int
	}{
		{"whole_page", openPage, ids(3), "", false, 3, nil, 3},
		{"no_invoices", openPage, nil, "", false, 0, nil, 0},
		{"one_invoice_missing", openPage, ids(3), "inv-1", false, 1, errInvoiceMissing, 2},
		{"page_already_closed", closedPage, ids(3), "", false, 0, context.Canceled, 1},
		{"request_budget_spent", expiredPage, ids(3), "", false, 0, context.DeadlineExceeded, 1},
		{"customer_navigates_away", openPage, ids(3), "", true, 1, context.Canceled, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.page()
			defer cancel()

			var seen []string
			fetch := billing(tc.missing, &seen)
			if tc.leaving {
				fetch = leavingAfterFirst(cancel, &seen)
			}

			docs, err := NewInvoiceClient(fetch).FetchAll(ctx, tc.ids)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("FetchAll() error = %v, want %v", err, tc.wantErr)
			}
			if len(docs) != tc.wantDocs {
				t.Errorf("FetchAll() = %v, want %d documents", docs, tc.wantDocs)
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("billing service called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
		})
	}
}
