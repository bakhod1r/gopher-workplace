# Cancelled, but Why?

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A refund runs as a short pipeline: check the ledger, call the gateway, write the receipt. The first failing step cancels the run so nothing downstream fires twice, and records its own error as the cause. Support's queue is now full of refunds that failed with `context.Canceled` and nothing else — the reason is being thrown away at the exit.

The code in [refundcause.go](refundcause.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `IssueRefund` so that:

1. A completed pipeline returns nil.
2. A step failure cancels the run and is returned to the caller as itself, not as `context.Canceled`.
3. An already-cancelled checkout surfaces as `context.Canceled`, an expired one as `context.DeadlineExceeded`.
4. No step runs after a failure.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  IssueRefund(ctx, all steps ok)
Output: nil
```

**Example 2:**

```
Input:  IssueRefund(ctx, ledger reports a duplicate)
Output: ErrDuplicateRefund
```

_Explanation:_ the cause survives the cancellation.

**Example 3:**

```
Input:  IssueRefund(cancelled ctx, steps)
Output: context.Canceled
```

_Explanation:_ with no richer cause, the plain sentinel is the answer.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.WithCancelCause`** | Cancels like `WithCancel`, but records a caller-supplied reason. |
| 2 | **`ctx.Err()` vs `context.Cause(ctx)`** | `Err` always flattens to the sentinel; `Cause` returns the recorded reason. |
| 3 | **Cause defaults** | With no cause given, `Cause` returns exactly what `Err` would — so it is never the worse choice. |

## Hint

The pipeline goes to the trouble of recording a cause. Who reads it?

## Validate

```bash
make verify
go test -race ./...
```
