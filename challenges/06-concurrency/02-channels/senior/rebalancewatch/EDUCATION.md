# Partition Rebalance Watch

## Intuition

A producer goroutine has one obligation: close the channel when it stops producing. The loop-exhausted path honours it. The revoke path — the interesting one, the one that only fires during a rebalance — returns straight out and leaves every consumer parked for ever.

## Approach

1. Find the exits: the `return` in the revoke branch and the end of the loop.
2. Only the second closes `out`.
3. Close before returning on the revoke path (or hoist a single `defer close(out)` to the top of the goroutine).

## Solution

```go
		for _, notice := range notices {
			if notice == revoke {
				// CHANGE CODE BELOW THIS LINE
				close(out)
				return
				// CHANGE CODE ABOVE THIS LINE
			}
			out <- notice
		}
		close(out)
```

## Walkthrough

Notices `p1, revoke, p2`: `p1` is delivered, the revoke is recognised, and the buggy goroutine returns. `out` is never closed and has no sender left, so the member's `range` blocks for ever — the member holds its partitions from the coordinator's point of view while doing nothing. Closing on the revoke path ends that loop immediately, and the no-revoke path is untouched.

## Pitfalls

- Sending a sentinel value instead of closing: every consumer must then know the sentinel, and `range` still never ends.
- `break` in place of the `return`: it also reaches the trailing close, and is the tidier fix — as long as nothing else follows the loop.
- Closing from the consumer once it decides it has seen enough: that is the producer's job, and it panics the producer's next send.
- Assuming garbage collection cleans up a blocked consumer; a goroutine parked on a channel is never collected.
