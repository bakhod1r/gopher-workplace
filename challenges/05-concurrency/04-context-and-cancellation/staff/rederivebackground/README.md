# Re-derive Background

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Every upstream call runs through a retry ladder, and each attempt gets its own timeout so one stalled attempt cannot eat the whole request budget. Callers give up constantly — a cancelled request is ordinary traffic — and an attempt must die when its caller does.

The code in [rederivebackground.go](rederivebackground.go) compiles, retries correctly, and gives every attempt a deadline. Under load the process fills with attempts belonging to callers that walked away long ago. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Call` so that:

1. Every attempt has its own per-attempt deadline.
2. Cancelling the caller's context ends the in-flight attempt and `Call` returns `context.Canceled`.
3. Exhausting the ladder without cancellation returns `ErrAttemptsExhausted`.
4. After 20_000 abandoned calls, every attempt has ended and the goroutine count is back at its baseline.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Call(ctx, 3, time.Second, succeedsFirst)     => nil
```

**Example 2:**

```
Call(cancelledCtx, 3, time.Hour, blocking)   => context.Canceled
```

**Example 3:**

```
Call(ctx, 2, time.Second, alwaysFails)       => ErrAttemptsExhausted
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Propagation is structural** | A context tree only carries cancellation down the edges you actually create. |
| 2 | **`context.Background()` deep in a chain** | It severs the chain silently: the child still has a deadline, so it *looks* supervised. |
| 3 | **A timeout is not a cancellation path** | An hour-long attempt timeout means an abandoned caller waits an hour. |
| 4 | **Goroutine ceiling as the oracle** | The retry logic is provably correct in isolation; only cancellation under load exposes the break. |

## Hint

Every attempt has a deadline, so the timeout half is fine. Ask what the attempt context's *parent* is.

## Validate

```bash
make verify
go test -race ./...
```
