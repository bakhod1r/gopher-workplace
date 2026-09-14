# Stage Timeout

## Intuition

One `WithTimeout` outside the loop is a budget for the *batch*, not for an item. The first few items consume it and everything after them is measured against a context that has already expired — so the failure rate depends on the batch size, not on whether anything was actually slow. A three-item batch passes; a fifty-thousand-item batch fails almost entirely, and the errors say `DeadlineExceeded` on work that took a millisecond.

The scope of a budget has to match the scope of the promise. A per-item SLA means a context per item: created as the item starts, cancelled when it finishes.

`cancel()` goes at the end of the iteration rather than in a `defer`. Deferred calls run when the *function* returns, so in a fifty-thousand-item loop they would pile up, holding every timer and every child registration until the batch was over.

## Approach

1. Create the context inside the loop, derived from the caller's `ctx`.
2. Run the item with it.
3. Cancel it at the end of that iteration.

## Solution

```go
for i, item := range items {
	itemCtx, cancel := context.WithTimeout(ctx, perItem)
	errs[i] = do(itemCtx, item)
	cancel()
}
```

## Walkthrough

- `TestFastItemsAllSucceed` passes with the bug: twenty fast items fit inside a single 50ms budget.
- `TestLongBatchDoesNotExhaustTheBudget` is the discriminator — 200 items of 1ms each, which is 200ms of work against one 50ms budget — and it fails partway through, exactly as production would.
- `TestStuckItemIsCancelled` keeps the SLA real and checks the neighbours are unaffected, which rules out dropping the timeout altogether.
- `TestCallerCancellationStillApplies` keeps the parent in the chain, so deriving from `context.Background()` fails.
- Calling `cancel()` per iteration rather than deferring it is what keeps the timers bounded on a fifty-thousand-item batch.

## Pitfalls

- A timeout whose scope is wider than the promise it implements — the defect here.
- `defer cancel()` inside the loop: correct semantics, and it holds every context until the batch finishes.
- Skipping `cancel` entirely: each context stays registered on the parent until its deadline, which on a long batch is a real leak.
- Applying the per-item budget to a batch that genuinely has an overall deadline: then both apply, and the caller's context is what carries the outer one.
