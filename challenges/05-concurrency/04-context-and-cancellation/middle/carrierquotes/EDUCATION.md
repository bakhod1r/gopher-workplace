# Bounded Fan-Out with Results in Order

## Intuition

Unbounded fan-out is a denial-of-service attack on your own dependencies. Twenty concurrent calls to a rate-limited carrier API do not produce twenty quotes; they produce twenty 429s. `errgroup.SetLimit` turns the fan-out into a small worker pool with no extra machinery: `g.Go` simply blocks until a slot is free.

The ordering half has an equally small answer. A pre-sized slice is `len` independent memory locations, and a goroutine that writes only to `quotes[i]` shares nothing with its siblings — no mutex, no channel, no sorting afterwards, and the result is in input order by construction. `append` from several goroutines is the opposite: it mutates one shared slice header, which is a data race and loses the ordering anyway.

## Approach

1. Guard on `ctx.Err()`; return early for an empty carrier list.
2. `quotes := make([]int, len(carriers))`.
3. `g, gctx := errgroup.WithContext(ctx)`; `g.SetLimit(maxParallel)` when positive.
4. For each `i, carrier`: `g.Go` a closure calling `quote(gctx, carrier)` and assigning `quotes[i]`.
5. `g.Wait()`: on error return `nil, err`; otherwise `quotes, nil`.

## Solution

```go
import (
	"context"

	"golang.org/x/sync/errgroup"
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
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(carriers) == 0 {
		return nil, nil
	}

	quotes := make([]int, len(carriers))

	g, gctx := errgroup.WithContext(ctx)
	if maxParallel > 0 {
		g.SetLimit(maxParallel)
	}

	for i, carrier := range carriers {
		g.Go(func() error {
			price, err := quote(gctx, carrier)
			if err != nil {
				return err
			}
			quotes[i] = price
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}
	return quotes, nil
}
```

## Walkthrough

- **All carriers quote.** Three goroutines write three distinct indices, and `Wait` returns nil. The result order matches the input order even though completion order is arbitrary — the second test case makes that explicit by reordering the input and expecting the prices to follow.
- **Limit respected.** With `maxParallel = 2` the third `g.Go` blocks until one of the first two finishes. The test tracks the peak number of concurrent calls and asserts it never exceeds the limit.
- **One carrier fails.** Its error is recorded by the group and `gctx` is cancelled. The partly filled `quotes` slice is thrown away: returning it would show a checkout page with a 0 EUR option, which is worse than an error.
- **Failure cancels the others.** The blocking carrier is parked on `<-qctx.Done()` and wakes as soon as the sibling fails; the test proves that by receiving from a channel rather than by timing anything.
- **Dead checkout.** Guarded before any goroutine exists — no calls, no allocation, and a truthful `context.Canceled`.
- Writes to `quotes[i]` are safe without a mutex, and `Wait` provides the happens-before edge that makes the caller's read of the whole slice safe. `go test -race` confirms it.

## Pitfalls

- `append(quotes, price)` inside the goroutines: a data race on the slice header, and an arbitrary order even when it happens not to crash.
- Calling `g.SetLimit` after the first `g.Go` — it panics. And `SetLimit(0)` blocks forever on the first `Go`, which is why a non-positive limit is treated as "unlimited" here.
- Passing `ctx` instead of `gctx` to `quote`: the group still collects the error, but nothing is ever cancelled and the sibling calls run to completion.
- Returning the partly filled slice alongside the error, so a careless caller renders zeros as prices.
- Assuming a bounded group finishes in input order. The limit bounds concurrency; it does not order completion — the indexed slice is what orders the result.
