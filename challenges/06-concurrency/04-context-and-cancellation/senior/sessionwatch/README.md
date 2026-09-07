# A Watcher That Survived Logout

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Every logged-in session gets a background watcher that revalidates it against the identity provider on each tick. Logout cancels the session context. Under load the process accumulates one watcher per session that ever existed, and revoked sessions keep being revalidated long after the user signed out.

The code in [sessionwatch.go](sessionwatch.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `WatchSession` so that:

1. The watcher stops as soon as the session context ends, reporting `ctx.Err()`.
2. It also stops when the provider rejects the session, reporting that error.
3. It stops silently when the tick channel is closed.
4. The returned channel is closed when the goroutine is gone, in every case.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  WatchSession(ctx, ticks, ok provider), then cancel(ctx)
Output: context.Canceled, channel closed
```

**Example 2:**

```
Input:  WatchSession(ctx, ticks, provider that rejects), one tick
Output: errSessionRevoked
```

**Example 3:**

```
Input:  WatchSession(ctx, ticks, ok provider), then close(ticks)
Output: channel closes with no error
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Goroutine lifetime** | A goroutine ends only when its function returns; a cancelled context does not stop it. |
| 2 | **`select` on `Done` and work** | Waiting on a channel *and* on cancellation is exactly what `select` is for. |
| 3 | **Signalling completion** | Closing the result channel is what lets the caller prove the goroutine is gone. |

## Hint

The watcher is blocked on exactly one channel. Which other channel should it be able to wake on?

## Validate

```bash
make verify
go test -race ./...
```
