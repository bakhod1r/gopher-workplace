# Deadline Extend

## Intuition

A derived context can only ever tighten its parent's bound. `WithTimeout(parent, d)` means "the earlier of *parent's* deadline and now+d" — there is no API for granting more time, because more time is not the caller's to grant.

`context.WithoutCancel` is the exception, and it is deliberate: it keeps the parent's *values* and drops its cancellation and deadline entirely. That is the right tool when work must genuinely outlive the request — flushing an audit record, say. Used as a way to be generous with a downstream call, it silently converts every slow backend call into work that no longer belongs to anyone.

The plausible-sounding comment is the trap: "so a nearly-expired request does not cut a call short" describes exactly the behaviour that is required.

## Approach

1. Derive the per-call context from the request context.
2. Keep the `d` budget — it composes, taking whichever bound comes first.
3. Keep `defer cancel()` to release the timer as soon as the call returns.

## Solution

```go
callCtx, cancel := context.WithTimeout(ctx, d)
```

## Walkthrough

- `TestCallGetsItsOwnBudget` and `TestShorterBudgetStillApplies` pass with the bug: when the budget is the tighter bound, detaching changes nothing.
- `TestRequestDeadlineBoundsTheCall` is the discriminator — 20ms of request left against an hour-long budget — and the wait is bounded so the failure is reported rather than hung on.
- `TestRequestCancellationStopsTheCall` repeats the scenario 200 times with an explicit cancel, then settles the goroutine count: one orphan per request is exactly how a connection pool dies.
- The error identity matters and is asserted: `Canceled` for a cancelled request, `DeadlineExceeded` for an expired one.

## Pitfalls

- `context.WithoutCancel` (or `Background`) used to extend a budget — the defect here.
- Comparing `d` against `time.Until(deadline)` and picking the smaller yourself: correct but redundant; `WithTimeout` already does it.
- Forgetting `defer cancel()`: the child stays registered on the parent, and long-lived requests accumulate children.
- Detaching *and* forgetting the timeout: then the call is bounded by nothing at all.
