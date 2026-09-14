# Ledger Invoice Batcher

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

Billing posts each night's invoice run to the ledger API. The API charges per call, so invoices are grouped into batches, and the batches go out in parallel to fit the nightly window. If the ledger rejects one batch the whole run is void, so the remaining batches must be cancelled rather than left to write rows accounting will have to reverse.

## Task

Implement the stubbed function in [invoicebatcher.go](invoicebatcher.go) so that:

1. Cut `invoices` into batches of at most `size`, in order; a `size` of zero or less means one batch holding everything.
2. Post every batch concurrently and flatten the receipt IDs back into the original invoice order.
3. Return `ctx.Err()` with a nil slice when the caller's context is already finished.
4. On the first post error, cancel the other batches and return that error with a nil slice.
5. Return `nil, nil` for an empty run.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  PostBatches(live ctx, invoices a..e, 2, post)
Output: ["posted:a" "posted:b" "posted:c" "posted:d" "posted:e"], nil
```

**Example 2:**

```
Input:  PostBatches(live ctx, invoices [a bad-1 c], 2, post)
Output: nil, errPost
```

**Example 3:**

```
Input:  PostBatches(cancelled ctx, invoices [a b], 2, post)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Batching stage | Slicing `invoices[i:end]` with a clamped `end` groups a stream without copying it. |
| 2 | Fan-out over batches | One goroutine per batch, each owning `results[i]`, needs no mutex and keeps order. |
| 3 | Derived cancellation | `context.WithCancel(ctx)` plus `defer cancel()` lets one failure stop siblings and always releases the context. |
| 4 | First-error capture | A mutex around `firstErr` makes "record the first failure and cancel once" safe under concurrency. |

## Hint

Build `[][]Invoice` first, then treat each batch exactly like a fan-out job: `results[i] = ids`. Flatten with `append(out, r...)` only after `wg.Wait()`.

## Validate

```bash
make verify
```
