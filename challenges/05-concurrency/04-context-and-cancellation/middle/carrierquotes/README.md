# Bounded Fan-Out with Results in Order

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

Checkout asks every shipping carrier for a price at once. Two constraints shape the code. The carrier APIs share a rate limit, so no more than a handful of calls may be in flight — `errgroup.SetLimit` gives you that for free. And the prices must come back in the order the carriers were configured, because the page renders them as a list; the classic Go answer is a pre-sized slice where each goroutine writes to its own index, which needs no mutex at all.

## Task

Implement the exported function(s) in [carrierquotes.go](carrierquotes.go) so that:

1. Return `(nil, ctx.Err())` if the checkout context is already finished; an empty carrier list returns `(nil, nil)`.
2. Allocate `quotes := make([]int, len(carriers))` before starting anything.
3. Build `g, gctx := errgroup.WithContext(ctx)` and apply `g.SetLimit(maxParallel)` when `maxParallel > 0`.
4. Start one `g.Go` per carrier, passing `gctx` to `quote` and writing the price to `quotes[i]` — its own index, never `append`.
5. Return `(nil, err)` if `g.Wait()` reports an error, otherwise `(quotes, nil)`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  QuoteAllCarriers(live ctx, ["ups", "dhl", "fedex"], 3, quote)
Output: [1200, 1450, 1310], nil
```

**Example 2:**

```
Input:  QuoteAllCarriers(live ctx, ["fedex", "ups", "dhl"], 2, quote)
Output: [1310, 1200, 1450], nil   (order follows the input, not completion)
```

**Example 3:**

```
Input:  QuoteAllCarriers(live ctx, ["dhl"(fails), "slow-post"], 2, quote)
Output: nil, errCarrier   (the in-flight sibling is cancelled)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`errgroup.SetLimit`** | Caps goroutines in flight; `g.Go` blocks until a slot frees. Must be called before the first `g.Go`. |
| 2 | **Index-per-goroutine writes** | Distinct indices of one slice are distinct memory, so concurrent writes need no lock — and the order is free. |
| 3 | **Partial results are not results** | When one quote is missing the cheapest option may be wrong, so the whole fan-out fails. |

## Hint

`make([]int, len(carriers))` up front, then `quotes[i] = price` inside the goroutine. Never `append` from a goroutine.

## Validate

```bash
make verify
```
