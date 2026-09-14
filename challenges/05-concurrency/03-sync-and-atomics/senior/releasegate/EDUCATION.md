# Release Gate

## Intuition

`Signal` and `Broadcast` are not interchangeable performance knobs; they encode how many waiters the state change satisfies.

`Signal` is right when the event hands over exactly one unit of something — one item pushed onto a queue, one connection returned to a pool. Waking a second waiter would only make it re-check and park again.

`Broadcast` is right when the state change makes *every* waiter eligible. A sticky release flag is the archetype: `released = true` is now true for all eight parked workers, so waking one and leaving seven asleep is a permanent lost wake-up — nobody will ever ring the bell again.

## Approach

1. Look at the predicate the waiters loop on: `!g.released`.
2. Ask how many waiters that predicate becomes false for when `Release` runs: all of them.
3. Therefore `Broadcast`.

## Solution

```go
func (g *Gate) Release() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.released = true
	g.cond.Broadcast()
}
```

## Walkthrough

- `TestReleaseFreesEveryWaiter` first parks eight workers, confirmed through the `Waiting` gauge with a bounded spin — no sleeps, and no chance of releasing before the fleet has arrived.
- Because the gauge is incremented under the same mutex `Wait` releases inside `cond.Wait`, `Release` cannot slip in before a counted worker is actually parked.
- With `Signal`, exactly one worker is woken; the test's channel receive then times out and reports `only 1 of 8 workers were released`, naming the seven still parked.
- `TestWaitAfterRelease` passes with the bug in place: late arrivals never wait, so they never need a wake-up. That is the trap — the fast path hides the defect.

## Pitfalls

- Using `Signal` "because it is cheaper": it is, and it is wrong whenever more than one waiter is satisfied by the change.
- Calling `Broadcast` outside the lock and mutating the flag inside it — a waiter can then evaluate the old flag and miss the wake-up.
- Dropping the `for` loop once `Broadcast` is in place; the loop is what makes a wake-up safe, not the wake-up call.
- Waking waiters before setting the state, which wakes them into a world that has not changed yet.
