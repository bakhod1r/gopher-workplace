# Single-flight Herd

## Intuition

The `inflight` map is created and then never used: every caller builds its own report. Nothing is wrong with the *values* — which is what makes this a load bug rather than a correctness bug — but a single cache expiry turns into 200 identical warehouse queries, and the warehouse is exactly the dependency that cannot absorb them.

Duplicate suppression has three moving parts and each one matters. The rebuild must be *registered before it starts*, or latecomers see nothing and start their own. The waiters need a latch to block on — `WaitGroup` with a count of one is the cheapest correct one. And the entry must be *removed when the build finishes*, or this layer silently becomes a permanent cache and stale reports are served forever.

The lock is held only around the map, never around `build`: holding it across a multi-second rebuild would serialise every key in the process.

## Approach

1. Under the lock, look for an in-flight rebuild for the key.
2. If one exists, wait on its latch and return its value.
3. Otherwise register a new entry — still under the same lock — then build outside it.
4. Release the latch, delete the entry, return the value.

## Solution

```go
g.mu.Lock()
if g.inflight == nil {
	g.inflight = make(map[string]*call)
}
if c, running := g.inflight[key]; running {
	g.mu.Unlock()
	c.wg.Wait()
	return c.val
}

c := &call{}
c.wg.Add(1)
g.inflight[key] = c
g.mu.Unlock()

c.val = build()
c.wg.Done()

g.mu.Lock()
delete(g.inflight, key)
g.mu.Unlock()

return c.val
```

## Walkthrough

- `TestSequentialCallsRebuild` passes with the bug and pins the "not a cache" half of the contract, so a fix that memoises the value fails.
- `TestStampedeCollapsesToOneRebuild` is the discriminator: 200 goroutines released together against a build that sleeps 20ms, asserting both the rebuild count and that every caller received the same value.
- `TestDifferentKeysAreIndependent` rules out a single global lock held across `build`, which would collapse unrelated keys into a queue.
- `TestLaterStampedesRebuildAgain` checks the entry is deleted — its lower bound fails a permanent cache, its upper bound fails a fix that stopped collapsing.
- Registering the entry *while still holding the lock used for the lookup* is what makes the suppression airtight; releasing between the two would leave a window in which several callers each start a rebuild.

## Pitfalls

- Building without registering — the defect here.
- Looking up and inserting under two separate lock acquisitions: a check-then-act race that lets duplicate builds through under exactly the load this exists for.
- Holding the mutex across `build`: correct, and it serialises every key in the process behind one slow report.
- Never deleting the entry: the stampede guard becomes an unbounded cache that serves the first result forever.
