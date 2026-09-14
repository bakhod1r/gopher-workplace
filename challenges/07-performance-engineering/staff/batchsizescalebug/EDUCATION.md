# The Batch Size That Does Not Scale

## Intuition

The budget says "at most `MaxFlushes` flushes for `n` records". Turning that into a batch size means dividing the records across the flushes: `n / MaxFlushes`, rounded up. The planted expression divides the other way, `MaxFlushes / n`, which for any realistic input is integer zero — so `max` hands back `MinBatch` forever and the flush count grows linearly with the backlog.

## Approach

1. Read the invariant off the constants: batches × flushes ≥ n.
2. Solve for the batch: `n / MaxFlushes`, rounded up so the last partial batch is covered.
3. Keep the `max(MinBatch, ...)` floor so tiny drains do not flush single records.

## Solution

```go
return max(MinBatch, (n+MaxFlushes-1)/MaxFlushes)
```

## Walkthrough

At n=100000: the buggy `MaxFlushes/n` is `64/100000`, which is 0 in integer arithmetic, so `BatchSize` returns the floor of 16 and `Drain` runs 100000/16 = 6250 flushes — nearly a hundred times the budget. The fixed expression gives `(100000+63)/64 = 1563`, so `Drain` runs `ceil(100000/1563) = 64` flushes, exactly on budget.

At n=100 the two agree: `64/100` is 0 and `(100+63)/64` is 2, and both are below the `MinBatch` floor of 16, so both return 16 and the drain takes 7 flushes. That is why the small-input tests pass with the bug present — the floor hides the inversion until the input is bigger than the budget.

## Pitfalls

- `n / MaxFlushes` without the rounding: at n=100000 that is 1562, and `ceil(100000/1562)` is 65 — one flush over budget, which is exactly the kind of off-by-one a ceiling budget is written to prevent.
- Raising `MinBatch`: it moves the threshold at which the problem appears but the flush count is still linear in n above it.
- Capping the loop at `MaxFlushes` iterations: the count is then bounded, but records past the cap are silently dropped and `Written` no longer equals n.
