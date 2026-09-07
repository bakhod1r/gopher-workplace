# Merge Drain

## Intuition

The planted `return` treats "one source closed" as "the merge is over". It is not: the other region may still have tens of thousands of events queued, and they are dropped silently — the merged stream closes cleanly, the consumer sees no error, and the data is simply gone.

Deleting the `return` is not enough either. A closed channel is *permanently ready* to receive: leave it as an arm of the `select` and the loop spins on it, yielding zero values forever. The idiom that solves both problems at once is to set the receiving variable to `nil`. A receive from a nil channel blocks forever, so the arm is effectively removed from the `select`, and the loop's condition becomes "at least one source is still live".

## Approach

1. On `ok == false`, disable that arm by assigning `nil` to the local channel variable.
2. Loop while `primary != nil || secondary != nil`.
3. `defer close(out)` then fires exactly once, after both sources are exhausted.

## Solution

```go
for primary != nil || secondary != nil {
	select {
	case v, ok := <-primary:
		if !ok {
			primary = nil
			continue
		}
		out <- v
	case v, ok := <-secondary:
		if !ok {
			secondary = nil
			continue
		}
		out <- v
	}
}
```

## Walkthrough

- Small cases like `primary_only` can pass with the bug: whichever source closes first ends the merge, and if the other was already drained nothing is lost.
- `lopsided` and `TestSecondaryOutlivesPrimary` are the discriminators — a one-event primary closes almost immediately while 50_000 secondary events are still coming.
- `collect` drains under a timeout, so a merge that never closes is a failure rather than a hang.
- The 200-round test both amplifies the loss (a partial merge shows up as a short count every round) and checks that each round's goroutine is gone at the end.
- The parameters are the *local* variables `primary` and `secondary`; assigning nil to them affects only this goroutine's view, never the caller's channels.

## Pitfalls

- `return` on the first close — the defect here.
- Dropping the `return` without nilling the channel: the `select` then busy-loops on the closed arm and burns a core.
- Tracking "done" with a counter but keeping the closed arm in the `select`: same hot loop.
- Closing `out` from both arms instead of once via `defer`: `close of closed channel`.
