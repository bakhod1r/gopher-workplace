# Shard Rebalance

## Intuition

`context.WithCancel` hands back a function you are *required* to call. It is not cleanup-if-you-feel-like-it: until it runs, the child context stays attached to its parent, the child's `Done` channel is never closed, and everything waiting on that channel waits forever.

The planted bug reads the previous `CancelFunc` out of the map, assigns the new one over it, and then discards the old value. Every observable the coordinator exposes still looks right — one entry per shard, the newest owner in place. What is invisible is that each rebalance stranded a monitor goroutine on a `Done` channel that nobody can ever close, because the only function that could close it has been garbage.

Under `context.Background()` there is no parent cancellation to save you. This is the difference between a bug that shows up in a unit test and one that shows up as a slow process death three weeks into a deploy.

## Approach

1. Swap the map entry under the lock, keeping the previous value.
2. Release the lock — cancelling while holding it invites a lock-ordering problem with whatever the monitor does.
3. If there was a previous lease, call its cancel function. That closes its `Done` channel, its monitor exits, and the child detaches from the parent.

## Solution

```go
func (c *Coordinator) Assign(parent context.Context, shard string) {
	ctx, cancel := context.WithCancel(parent)

	c.mu.Lock()
	previous, existed := c.assigned[shard]
	c.assigned[shard] = cancel
	c.mu.Unlock()

	if existed {
		previous()
	}

	c.live.Add(1)
	go func() {
		<-ctx.Done()
		c.live.Add(-1)
		c.retired.Add(1)
	}()
}
```

## Walkthrough

- `reassign_same_shard` is the smallest reproduction: two assignments, one retirement expected. With the bug, `Retired()` never reaches 1 and the bounded settle loop reports the timeout instead of hanging.
- `TestRebalanceRetiresEveryPreviousLease` is the pressure test. 10_000 rebalances under `context.Background()` should leave exactly one live lease; the buggy version leaves 10_000, all unreachable.
- The goroutine assertion is the ceiling: after the final `Release`, `runtime.NumGoroutine()` must come back within a small constant of where it started. That is the property that actually matters in production.
- `TestManyShardsReleaseCleanly` runs the same shape across 500 shards × 20 rounds, which is where the leak becomes a resident-memory graph rather than a curiosity.

## Pitfalls

- `defer cancel()` inside `Assign`: that cancels the lease you just created, at the end of the call.
- Cancelling while holding the coordinator mutex: correct today, deadlock-prone the moment a monitor needs the same lock.
- Storing the context instead of the cancel function — you can then observe the leak but never fix it.
- Relying on the parent being cancelled eventually: for a process-lifetime parent, "eventually" is never.
