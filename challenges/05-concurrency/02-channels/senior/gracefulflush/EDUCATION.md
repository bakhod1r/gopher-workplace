# Consumer Offset Commit

## Intuition

Any batching component has two ways to stop, and both must flush. The code already gets this right for the `stop` signal — the bug is that the *other* exit, the one taken on every clean end of stream, forgets.

## Approach

1. Find every `return` in the loop: one in the `!ok` branch, one in the `stop` arm.
2. The `stop` arm commits `pending` when `seen > 0`.
3. Give the end-of-stream branch the same flush before returning.

## Solution

```go
		case offset, ok := <-offsets:
			if !ok {
				// CHANGE CODE BELOW THIS LINE
				if seen > 0 {
					committed = append(committed, pending)
				}
				return committed
				// CHANGE CODE ABOVE THIS LINE
			}
```

## Walkthrough

Offsets `1,2,3` with `every` 2. Offset 2 completes a batch and is committed; offset 3 sets `pending = 3, seen = 1`. The stream closes, and the buggy branch returns `[2]` — the consumer restarts at 2 and reprocesses message 3 for ever after. With the flush, `seen == 1 > 0`, so 3 is committed and the result is `[2 3]`. On a stream that ends exactly on a boundary, `seen == 0` and nothing extra is committed.

## Pitfalls

- Flushing unconditionally: a stream ending on a boundary then commits the last offset twice.
- Testing `pending != 0` instead of `seen > 0` — offset 0 is a real offset, and it would be dropped.
- Committing on every message "to be safe", which is precisely the broker load the batching exists to avoid.
- Resetting `pending` on commit but not `seen`, which makes both exits disagree about what is outstanding.
