# The Window Closed, Not Just the Deadline

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Dispatch batches must reach the carrier inside a booking window, so the run context is built with `WithTimeoutCause` and `ErrWindowClosed` as the reason. Warehouse operators see `context deadline exceeded` on their screens and have no idea whether they missed the window or the system broke.

The code in [dispatchcause.go](dispatchcause.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Dispatch` so that:

1. A successful dispatch returns nil.
2. A window that runs out is reported as `ErrWindowClosed`, not as the raw deadline error.
3. An operator cancel surfaces as `context.Canceled`; a shift deadline as `context.DeadlineExceeded`.
4. A carrier error that is not context-related is returned unchanged.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Dispatch(ctx, time.Minute, carrier that accepts)
Output: nil
```

**Example 2:**

```
Input:  Dispatch(ctx, 0, carrier honouring its context)
Output: ErrWindowClosed
```

_Explanation:_ the timeout's cause, not `context.DeadlineExceeded`.

**Example 3:**

```
Input:  Dispatch(cancelled ctx, time.Minute, carrier)
Output: context.Canceled
```

_Explanation:_ no cause was attached upstream, so the sentinel is the answer.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.WithTimeoutCause`** | Times out like `WithTimeout`, recording a domain reason for the expiry. |
| 2 | **`context.Cause` vs `Err`** | `Err` reports the mechanism; `Cause` reports the reason someone recorded. |
| 3 | **Sensible defaults** | With no cause attached, `Cause` returns what `Err` would — reading `Cause` is never worse. |

## Hint

The window is created with a reason attached. Follow that reason to the return statement.

## Validate

```bash
make verify
go test -race ./...
```
