# Replica Write Quorum

## Intuition

Fan-in has three roles — senders, closer, drainer — and the closer cannot be the drainer. Waiting for the senders on the same goroutine that is supposed to receive from them is a circular dependency: everyone is waiting for someone who is waiting for them.

## Approach

1. Trace the block: each replica goroutine parks on the unbuffered `acks <- ...`.
2. The coordinator parks on `wg.Wait()`, which needs those sends to complete.
3. Move the wait-and-close onto its own goroutine so the caller can proceed to the drain loop.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	go func() {
		wg.Wait()
		close(acks)
	}()
	// CHANGE CODE ABOVE THIS LINE

	replies := make([]string, len(replicas))
	for a := range acks {
		replies[a.index] = a.reply
	}
```

## Walkthrough

Two replicas: both goroutines evaluate `write` and park on the send, since nothing is receiving yet. The coordinator sits in `wg.Wait()` waiting for `Done`, which cannot happen until those sends complete. With the wait moved to its own goroutine the caller reaches `range acks` immediately; each ack is received, each goroutine finishes, `wg.Wait()` returns in the helper goroutine, `close(acks)` ends the range, and the indexed replies come back in order.

## Pitfalls

- Buffering `acks` to `len(replicas)`: it works, and it silently changes the design from a rendezvous to a queue — worth doing deliberately, not as a deadlock patch.
- Dropping `close(acks)` after moving the wait: the drain loop then never ends.
- Collecting with a counted `for i := 0; i < len(replicas); i++` loop and no close — correct, but it re-derives what `range` plus a closer already expresses.
- Calling `wg.Wait()` inside the drain loop's body, which deadlocks on the very first iteration.
