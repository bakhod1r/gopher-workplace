# Waiting on a WaitGroup, with a Deadline

**Level:** middle
**Topic:** 06-concurrency → 04-context-and-cancellation

## Context

This is the second half of `http.Server.Shutdown`: stop accepting connections, then wait for the handlers that are still running — but not forever. The orchestrator will send `SIGKILL` when the grace period ends, so a drain that cannot give up is a drain that gets killed mid-request. `sync.WaitGroup.Wait` has no context-aware form; it blocks and nothing can interrupt it. The idiom is to move the blocking call into a goroutine that closes a channel when it returns, and then `select` on that channel against `ctx.Done()`.

## Task

Implement the exported function(s) in [inflightwait.go](inflightwait.go) so that:

1. Call `closeListeners()` first, unconditionally — even when the context is already finished.
2. Create `drained := make(chan struct{})` and start a goroutine that calls `inflight.Wait()` and then closes it.
3. `select` on `<-drained`, returning `(true, nil)`, and on `<-ctx.Done()`, returning `(false, ctx.Err())`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  DrainInflight(live ctx, WaitGroup with nothing in flight, close)
Output: true, nil
```

**Example 2:**

```
Input:  DrainInflight(live ctx, WaitGroup whose 2 handlers finish, close)
Output: true, nil
```

**Example 3:**

```
Input:  DrainInflight(expired ctx, WaitGroup with 1 handler still running, close)
Output: false, context.DeadlineExceeded   (listeners still closed)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Making a blocking call selectable** | Wrap it in a goroutine that signals a channel; then `select` gives it a deadline. |
| 2 | **The waiter goroutine is not a leak** | It ends by itself when the handlers finish, even if the select already returned on the timeout. |
| 3 | **Order of shutdown steps** | Stop accepting *before* waiting, or the set you are waiting for keeps growing. |

## Hint

`close(drained)` is the signal — a closed channel is permanently ready, so the receive needs no value.

## Validate

```bash
make verify
```
