# The Per-Batch Budget Lets A Run Blow Through Its GC Headroom

## Intuition

The heap target `L*(1+G/100)` is where the next collection begins, not how much may be allocated before it. The spendable amount is the difference between the target and the live set — `L*G/100`, which is what `Headroom` already returns. Dividing the target instead of the headroom hands out `L/n` extra bytes per batch, so a run overspends by the entire live heap.

## Approach

1. Take the headroom, not the target.
2. Divide it across the batches.

## Solution

```go
return Headroom(liveBytes, growthPercent) / int64(batches)
```

## Walkthrough

At GOGC=100 the target is twice the live set, so the budget comes out twice too large — a factor that is easy to read as a safety margin rather than a defect. At GOGC=25 it is five times too large, which is why the pipeline degrades faster on exactly the tuning meant to keep pauses short, and worst on the machines with the largest live heap.

`TestBudgetSplitsTheHeadroom` pins two worked examples. `TestBudgetNeverOverspendsTheHeadroom` is the dial: it sweeps live sizes up to seven gigabytes, six growth targets and batch counts to 4096, and asserts the resource inequality `Budget * n <= Headroom` at every point, under a timeout.

## Pitfalls

- Computing the budget from the heap limit rather than from the live set, which ignores what the process is already holding.
- Applying the growth ratio to a figure that was already scaled once, compounding it.
- Integer division rounding up somewhere in the chain: the per-batch figure must round down, or the sum crosses the ceiling on the last batch.
