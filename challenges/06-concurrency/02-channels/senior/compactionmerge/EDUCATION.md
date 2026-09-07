# LSM Segment Compaction

## Intuition

"Wait for the producer, then read what it produced" is a natural sentence and an impossible program when the channel is unbuffered. The producer's last act is a send, and a send only completes when someone receives — so waiting first guarantees that nobody ever will.

## Approach

1. Trace the block: the compactor parks on `merged <- ...`, so `close(finished)` never runs.
2. The caller parks on `<-finished`, so the drain loop is never reached.
3. Remove the wait from before the drain; the `range` ends when the compactor closes `merged`, which already proves it finished.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	// CHANGE CODE ABOVE THIS LINE

	var out []string
	for name := range merged {
		out = append(out, name)
	}
	<-finished
```

## Walkthrough

One segment: the compactor computes the new name and parks on the unbuffered send. The caller is sitting on `<-finished`, which cannot be closed until that send completes — a two-party deadlock the runtime cannot even report, because the test harness's own goroutines are still runnable. With the wait moved below, the caller drains each name as the compactor produces it, the compactor closes `merged`, the `range` ends, and the final `<-finished` returns immediately on the already-closed channel.

## Pitfalls

- Buffering `merged` to `len(segments)`: it returns, and the level is now fully materialised in memory — exactly what the unbuffered design was protecting against.
- Deleting `finished` and the `<-finished` entirely: correct here, and it removes the only place a future "did the compactor panic?" check could hook in.
- Draining in a goroutine and returning early, which returns a partially filled slice while the compactor is still writing to it.
- Closing `merged` from the caller "to end the range": that panics the compactor's next send.
