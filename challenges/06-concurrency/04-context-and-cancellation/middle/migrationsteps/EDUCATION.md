# Roll the Schema Back on a Context the Deploy Cannot Kill

## Intuition

Cancellation is a signal to stop doing *new* work. It is not a signal to stop *undoing* work already done — those are opposite obligations, and they arrive at the same instant. Anything that must run precisely because a context was cancelled has to run on a different context, or it inherits the very cancellation that triggered it and does nothing.

Once you see it, the pattern shows up everywhere: rollbacks, compensating transactions, releasing a distributed lock, sending the "job aborted" notification, flushing a metric. All of them are triggered by cancellation, and all of them need `context.WithoutCancel` plus a small, explicit budget.

## Approach

1. Track two parallel facts: the applied names (the success result) and the applied steps (what to undo).
2. Write the rollback once as a closure: build `undoCtx` from `WithoutCancel(ctx)` + `WithTimeout(rollbackBudget)`, `defer cancel()` inside the closure, and walk the applied steps backwards.
3. In the forward loop, guard on `ctx.Err()`, then `Apply`.
4. Either failure calls the closure and returns `(nil, err)`.
5. Success returns the names.

## Solution

```go
import (
	"context"
	"time"
)

// Step is one schema migration together with its inverse.
type Step struct {
	Name string
	// Apply runs the forward migration.
	Apply func(ctx context.Context) error
	// Undo reverses it. It runs on a context detached from the deploy's
	// cancellation, because a rollback that is itself interrupted leaves the
	// schema in a state no version of the code understands.
	Undo func(ctx context.Context) error
}

// ApplySchema runs a migration set as an all-or-nothing deploy. Steps go
// forward in order under the deploy's context; the moment one fails — or the
// deploy is cancelled — every step already applied is undone in reverse order
// under a rollback budget of its own.
//
// It returns the names of the applied steps in order on success, and nil plus
// the reason for the abort otherwise: by the time it returns with an error, the
// schema is back where it started.
//
// Examples:
//
//	ApplySchema(ctx, [add_column, backfill], time.Minute) => ["add_column", "backfill"], nil
//	ApplySchema(ctx, [add_column, bad_step], time.Minute) => nil, the step's error (add_column undone)
//	ApplySchema(cancelled ctx, steps, time.Minute)        => nil, context.Canceled (nothing applied)
func ApplySchema(ctx context.Context, steps []Step, rollbackBudget time.Duration) ([]string, error) {
	var applied []string
	var undoable []Step

	rollback := func() {
		if len(undoable) == 0 {
			return
		}
		undoCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackBudget)
		defer cancel()

		for i := len(undoable) - 1; i >= 0; i-- {
			_ = undoable[i].Undo(undoCtx)
		}
	}

	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			rollback()
			return nil, err
		}
		if err := step.Apply(ctx); err != nil {
			rollback()
			return nil, err
		}
		applied = append(applied, step.Name)
		undoable = append(undoable, step)
	}

	return applied, nil
}
```

## Walkthrough

- **Clean deploy.** Three applies, no rollback, and the names come back in order. `undoable` is built but never walked.
- **Second step fails.** `add_column` is on the list, `backfill` never made it, so the rollback undoes exactly one step. The test asserts the *order* as well as the contents, because undoing forwards would try to drop a column another step still depends on.
- **First step fails.** Nothing was applied, so the closure returns before even constructing the rollback context — no point paying for a timer to undo nothing.
- **Deploy cancelled mid-set.** `backfill` succeeds and then aborts the deploy, so both steps are on the list. The next iteration's guard fires, and the rollback undoes `backfill` then `add_column` — on a context whose `Err()` is nil, which is the whole point. Had the rollback used `ctx`, both `Undo` calls would have seen `context.Canceled` and a real implementation would have returned immediately, leaving a half-migrated schema.
- **Already aborted.** The first guard fires with an empty applied list: nothing to undo, nothing applied, honest error.

## Pitfalls

- Running `Undo` on `ctx`: the rollback silently no-ops in exactly the situation it exists for.
- Using `context.Background()` for the rollback — it works, but the deploy's tracing and tenant values vanish from the audit trail of the most important part of the run.
- Creating a fresh timeout context per undone step: the budget is meant to bound the whole rollback, not each of twelve steps.
- Undoing in forward order, or undoing a step whose `Apply` failed — that step never happened, and undoing it can itself error.
- Returning the partially applied names next to the error. The contract is all-or-nothing; a caller that sees names assumes they are live.
- Letting an `Undo` error abort the rollback loop. The remaining steps are then left applied, which is strictly worse than a logged failure.
