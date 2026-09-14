# Budget Split

## Intuition

`WithTimeout(ctx, total)` means "`total` from *now*", and inside a retry loop "now" moves. Each attempt therefore starts a fresh budget, and the operation's real bound becomes `attempts × total`. The caller was promised 100ms and gets 500 — and the failing backend receives five full-length attempts instead of one, which is precisely the amplification that turns a slow dependency into an outage.

A budget is a property of the *operation*, so it should be computed once, as an absolute instant, before the first attempt. `context.WithDeadline(ctx, deadline)` then bounds every attempt by what remains: the second attempt gets less time than the first, and an attempt that starts after the deadline is born expired and returns immediately.

## Approach

1. Compute the operation's deadline once: `time.Now().Add(total)`.
2. Derive each attempt's context with `context.WithDeadline(ctx, deadline)`.
3. Leave the parent in the chain so the caller's own cancellation still wins.

## Solution

```go
// perAttempt bounds one attempt by what is left of the operation's budget.
deadline := time.Now().Add(total)
perAttempt := func(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithDeadline(ctx, deadline)
}
```

## Walkthrough

- The success and last-error tests pass with the bug: with a one-minute budget and instant attempts, nothing ever hits a deadline.
- `TestHangingBackendCostsOneBudget` is the discriminator — five hanging attempts against 100ms — and allows `3 × total` of slack so it fails on the 5× overshoot, not on scheduler noise.
- `TestAttemptsSeeShrinkingTime` pins the mechanism rather than the timing: attempt deadlines must not move outwards, which is exactly what a per-attempt duration does.
- `TestRequestCancellationEndsTheRetries` keeps the parent in play, so a "fix" that derives attempts from `Background` (which would also cap total time) still fails.
- `cancel()` is called after each attempt rather than deferred, because the loop may run many times and deferring inside a loop accumulates until the function returns.

## Pitfalls

- Per-attempt durations inside a retry loop — the defect here.
- Dividing the budget evenly (`total / attempts`): it bounds the total correctly but starves a slow-but-succeeding attempt of time it could have had.
- Computing the deadline inside the loop: identical to the bug, just spelled differently.
- Ignoring the parent context so retries continue after the caller has gone: bounded, and still wasted work.
