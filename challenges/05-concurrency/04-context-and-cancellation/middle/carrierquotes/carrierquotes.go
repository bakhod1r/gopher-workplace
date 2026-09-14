// Package carrierquotes — Gopher Workplace challenge.
package carrierquotes

import (
	"context"

	_ "golang.org/x/sync/errgroup"
)

// QuoteCarrier asks one shipping carrier what it would charge for the parcel.
type QuoteCarrier func(ctx context.Context, carrier string) (int, error)

// QuoteAllCarriers asks every carrier for a price at the same time and returns
// the quotes in the order the carriers were given, so the checkout page can
// render them in a stable order. Every quote is required: a missing carrier
// would silently change which option looks cheapest, so the first failure
// cancels the rest.
//
// At most maxParallel carriers are in flight at once — the carrier APIs share a
// rate limit, and a checkout that fans out to twenty of them at once gets every
// request throttled.
//
// It returns nil and the first error when any carrier fails, and ctx.Err() when
// the checkout context was already finished.
//
// Examples:
//
//	QuoteAllCarriers(ctx, ["ups", "dhl"], 2, quote) => [1200, 1450], nil
//	QuoteAllCarriers(ctx, ["ups", "bad"], 2, quote) => nil, the failing carrier's error
//	QuoteAllCarriers(cancelled ctx, carriers, 2, quote) => nil, context.Canceled
func QuoteAllCarriers(ctx context.Context, carriers []string, maxParallel int, quote QuoteCarrier) ([]int, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
