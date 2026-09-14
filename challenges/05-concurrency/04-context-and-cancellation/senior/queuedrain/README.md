# An Interrupted Drain Is Not a Finished One

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The consumer fetches a batch, works through it, and hands the supervisor a count and an error. A nil error tells the supervisor the batch is finished and the offset can be committed. Since a rebalance-heavy release, messages are going missing: they are committed but never processed.

The code in [queuedrain.go](queuedrain.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `DrainBatch` so that:

1. The loop stops as soon as the partition lease is gone.
2. Stopping early reports `ctx.Err()` — `context.Canceled` on a revoke, `context.DeadlineExceeded` on an expired lease.
3. The count is the number of messages actually handled.
4. A handler error stops the drain and is returned unchanged.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  DrainBatch(ctx, 5 msgs, ok handler)
Output: 5, nil
```

**Example 2:**

```
Input:  DrainBatch(revoked ctx, 5 msgs, ok handler)
Output: 0, context.Canceled
```

_Explanation:_ nothing is handled, and the caller is told why.

**Example 3:**

```
Input:  DrainBatch(ctx, 5 msgs, rebalance while msg-2 runs)
Output: 3, context.Canceled
```

_Explanation:_ msg-3 and msg-4 stay uncommitted for the next owner.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancellation is an error** | Stopping because the context ended is a failure to report, not a quiet success. |
| 2 | **`ctx.Err()` as the reason** | It distinguishes a revoke (`Canceled`) from an expired lease (`DeadlineExceeded`). |
| 3 | **Partial progress contracts** | Returning a count *and* a reason lets the caller decide what to commit. |

## Hint

Look at what the cancellation branch returns, then at what the supervisor does with a nil error.

## Validate

```bash
make verify
go test -race ./...
```
