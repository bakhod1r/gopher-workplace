# One Tiny Batch Dominates The Average

## Intuition

Dividing inside the loop throws away the batch size. Once each batch is a single per-operation number, a batch of one and a batch of ninety-nine are indistinguishable, and averaging them weights them equally.

## Approach

1. Accumulate total nanoseconds and total operations.
2. Divide once, at the end.

## Solution

```go
sum += float64(b.TotalN)
n += int(b.Ops)
```

## Walkthrough

With `{1, 100}` and `{99, 99}` the correct computation is `199 / 100 == 1.99`. The buggy version computes `(100/1 + 99/99) / 2 == 50.5`. Example 2 shows why the bug survives review: when both batches ran ten operations, both formulas give 15, and every test built from equal-sized batches passes.

## Pitfalls

- Reporting the mean of per-run `ns/op` numbers across benchmark runs of different `b.N` — the same bug, one level up.
- Dividing early anywhere an aggregate will later be combined with others.
- Guarding on the batch count rather than the operation count, so a set of empty batches divides by a non-zero `n`.
