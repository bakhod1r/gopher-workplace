# Give the Primary Vendor a Share, Not the Whole Budget

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

Address verification goes to a cheap vendor first and an expensive one only when the cheap one cannot answer. Hand the primary the raw request context and the design collapses the first time that vendor gets slow: it consumes the entire budget, the request times out, and the fallback that exists precisely for this moment is never called. The primary gets a *share* of the budget, carved with `WithTimeout`; the fallback gets what is left.

## Task

Implement the exported function(s) in [apifallback.go](apifallback.go) so that:

1. Return `("", ctx.Err())` immediately if the request context is already finished.
2. Call the primary on `context.WithTimeout(ctx, primaryShare)`, and release that timer as soon as the primary returns — before the fallback runs.
3. Return the primary's answer when it succeeds.
4. Before falling back, re-check `ctx.Err()`: if the *request* ended while the primary was working, return `("", ctx.Err())` and do not call the secondary.
5. Otherwise return `secondary(ctx)` — the caller's context, with whatever budget remains.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  VerifyWithFallback(live ctx, primary that answers, secondary, time.Hour)
Output: "primary: 1 Main St", nil   (secondary never called)
```

**Example 2:**

```
Input:  VerifyWithFallback(live ctx, primary honouring a 0 share, secondary, 0)
Output: "secondary: 1 Main St", nil   (the primary's timeout did not end the request)
```

**Example 3:**

```
Input:  VerifyWithFallback(live ctx, primary during which the client leaves, secondary, time.Hour)
Output: "", context.Canceled   (secondary never called)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Budget splitting** | A child `WithTimeout` bounds one dependency without ending the request that owns the overall budget. |
| 2 | **`ctx.Err()` vs the child's error** | The primary's `DeadlineExceeded` means "try the fallback"; the *request's* `DeadlineExceeded` means "stop". Same error value, opposite decisions. |
| 3 | **`cancel` before the next call** | Releasing the primary's timer before the fallback starts keeps it from outliving the step it belonged to. |

## Hint

Two `ctx.Err()` checks on the *parent*: one before the primary and one after it. The primary's own error never decides whether the request is over.

## Validate

```bash
make verify
```
