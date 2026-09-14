# The Flush Makes One Round Trip Per Sample

## Intuition

`limit` is the largest batch the collector will accept, so it is also the batch size to use. Planning batches of one satisfies the limit — one is not larger than a thousand — while leaving the batch count equal to the sample count. The plan is valid and useless.

## Approach

1. Take the batch size from the limit.
2. Let the loop hand the remainder to the last batch.

## Solution

```go
size := limit
```

The rest of the function already handles the tail: when fewer than `size` samples are left, the remainder becomes the final batch, so `Split(10, 4)` plans `[4 4 2]`.

## Walkthrough

Everything downstream of the bug is correct, which is what makes it survive review: the sizes sum to `n`, no batch exceeds the limit, and the reserved capacity `(n+size-1)/size` is exactly right for the plan that is actually produced. Only the relationship between the limit and the work is wrong. `TestSplitScalesWithTheLimitNotWithN` pins it by asserting the batch count at four million samples, which is the assertion a correctness-only test suite never makes.

## Pitfalls

- Using `n` as the batch size instead, which is the same bug mirrored: one batch that the collector rejects.
- Dropping the remainder by looping only while `left >= size`, which silently loses the tail of every capture.
- Treating a zero or negative limit as a batch size, which turns the loop into an infinite one.
