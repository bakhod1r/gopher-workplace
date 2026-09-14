# Cancel the Leader with a Cause

**Level:** middle
**Topic:** 06-concurrency → 04-context-and-cancellation

## Context

One replica of a scheduler holds a lease in etcd and does the work nobody else is allowed to do. Before each batch it renews the lease; the day the renewal fails, every layer below has to stop *now* — but "context canceled" is a useless thing to page an operator with, because it looks identical to a normal shutdown. `context.WithCancelCause` fixes exactly that: cancellation still propagates through the ordinary `Done` channel, and `context.Cause` recovers the real reason.

## Task

Implement the exported function(s) in [leaseheartbeat.go](leaseheartbeat.go) so that:

1. Derive `leaderCtx, abandon := context.WithCancelCause(ctx)` and `defer abandon(nil)`.
2. At the top of each term, return `(batches, context.Cause(leaderCtx))` if the leader context is finished.
3. Call `renew(leaderCtx)`. On failure, `abandon` the leader context with an error wrapping both `ErrLeaseLost` and the store's error, then return `(batches, context.Cause(leaderCtx))`.
4. Call `work(leaderCtx)`; return its error as-is on failure, and return `(batches, nil)` when it reports done.
5. Count a batch only when the work neither failed nor reported done.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  RunLeaderLoop(live ctx, renew that always succeeds, work with 3 batches)
Output: 3, nil   (4 renewals — the last term finds no work)
```

**Example 2:**

```
Input:  RunLeaderLoop(live ctx, renew that fails on term 2, work)
Output: 1, error wrapping both ErrLeaseLost and the store error
```

**Example 3:**

```
Input:  RunLeaderLoop(cancelled ctx, renew, work)
Output: 0, context.Canceled   (nothing renewed, nothing worked)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.WithCancelCause`** | The returned cancel takes an error; `ctx.Err()` still reports `context.Canceled`, while `context.Cause(ctx)` reports the error you supplied. |
| 2 | **`defer abandon(nil)`** | Cancelling with a nil cause on the way out releases the context without overwriting a cause already set. |
| 3 | **Cause of an inherited end** | When the *parent* ended, `context.Cause` on the child reports the parent's reason — `context.Canceled` or `context.DeadlineExceeded`. |

## Hint

`fmt.Errorf("%w: %w", ErrLeaseLost, err)` wraps two errors at once, so `errors.Is` finds both.

## Validate

```bash
make verify
```
