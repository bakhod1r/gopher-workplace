# Cancelled, but Why?

## Intuition

`context.WithCancelCause` splits two questions that `WithCancel` merges: *is this over?* and *why?* `ctx.Err()` only ever answers the first, flattening every reason to `Canceled`. `context.Cause(ctx)` answers the second, and falls back to the sentinel when nobody supplied a reason — so once a cause is being recorded, reading `Err()` is simply discarding it.

## Approach

1. Derive the run context with `context.WithCancelCause(ctx)` and `defer cancel(nil)`.
2. On a step failure, `cancel(err)` to record the reason and stop the pipeline.
3. At the exit, use `runCtx.Err() != nil` only as the *test* for whether the run ended badly.
4. Return `context.Cause(runCtx)` as the reason.

## Solution

```go
// Package refundcause — Gopher Workplace challenge.
package refundcause

import (
	"context"
	"errors"
)

// Step is one stage of the refund: ledger check, gateway call, receipt write.
type Step func(ctx context.Context) error

// ErrDuplicateRefund reports that the ledger already holds this refund.
var ErrDuplicateRefund = errors.New("refund already issued")

// IssueRefund runs the refund steps under a cancellable run context. The first
// failing step cancels the run *with its own error as the cause*, so the
// remaining steps stop and the caller still learns why — support cannot act on
// "cancelled", they need "duplicate refund" or "ledger unavailable".
//
// Examples:
//
//	IssueRefund(ctx, all steps ok)                   => nil
//	IssueRefund(ctx, ledger reports a duplicate)     => ErrDuplicateRefund
//	IssueRefund(cancelled ctx, steps)                => context.Canceled
func IssueRefund(ctx context.Context, steps []Step) error {
	runCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	for _, step := range steps {
		if err := step(runCtx); err != nil {
			cancel(err)
			break
		}
	}

	if runCtx.Err() != nil {
		return context.Cause(runCtx)
	}
	return nil
}
```

## Walkthrough

- `duplicate_refund` runs step one cleanly, then step two returns `ErrDuplicateRefund`.
- `cancel(ErrDuplicateRefund)` ends the run; step three never executes.
- At the exit `runCtx.Err()` is `context.Canceled` — true but useless — and the defect returns it, so support sees a cancellation.
- `context.Cause(runCtx)` returns `ErrDuplicateRefund`, and `checkout_abandoned` still reports `context.Canceled` because that is the parent's cause.

## Pitfalls

- The defect: returning `runCtx.Err()` discards the recorded cause. Fix: return `context.Cause(runCtx)`.
- Calling `context.Cause` on a context that was never cancelled — it returns nil, so keep `Err() != nil` as the guard.
- Forgetting `defer cancel(nil)` on the success path, leaking the context.
- Assuming `Cause` crosses a `WithoutCancel` boundary; a detached context has a cause of its own.
