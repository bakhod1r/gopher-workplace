# The Tail Of Every Batch

## Intuition

The loop flushes only when the batch fills. Whatever is left when the input runs out has never hit that boundary, so it needs an explicit drain — and that drain's condition is "not empty", not "full".

## Approach

1. Flush after the loop whenever the batch holds anything.

## Solution

```go
if len(batch) > 0 {
	flush(batch)
}
```

## Walkthrough

With 5 items and size 2, the loop flushes `[1 2]` and `[3 4]` and leaves `[5]` in the batch. The planted condition asks whether the leftover is exactly 2 — it never is, because the loop already flushed it if it were — so item 5 is silently dropped. `> 0` also keeps the even case correct: after the last full flush the batch is reset to length 0, so no empty call is made.

## Pitfalls

- Flushing unconditionally after the loop, which hands an empty batch to the callback on evenly divisible input.
- Moving the flush inside the loop's `else`, which flushes on every item.
- Testing only with `n % size == 0`, the single case where the bug is invisible.
