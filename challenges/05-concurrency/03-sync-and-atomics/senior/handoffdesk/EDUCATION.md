# Hand-off Desk

## Intuition

`sync.Cond.Wait` documents a precondition that is easy to read past: it must be called with `L` held. It then releases `L` and suspends the caller as a single atomic step, and re-acquires `L` before returning.

The planted version tries to do the locking by hand: check the predicate under the lock, unlock, then wait. Two things break at once. The obvious one is fatal — `Wait` calls `L.Unlock()` on a mutex nobody holds, and the runtime aborts the process. The subtle one would bite even if that were legal: between the unlock and the `Wait`, a producer can drop a parcel and signal, and the signal is lost because nobody is parked yet.

## Approach

1. Lock once, at the top.
2. Loop on the predicate with `Wait` inside the loop, lock still held.
3. Take the parcel and unlock. The lock is held continuously except while `Wait` has it released for you.

## Solution

```go
func (d *Desk) Collect() string {
	d.mu.Lock()
	d.waiting.Add(1)
	for len(d.parcels) == 0 {
		d.cond.Wait()
	}
	d.waiting.Add(-1)
	parcel := d.parcels[0]
	d.parcels = d.parcels[1:]
	d.mu.Unlock()
	return parcel
}
```

## Walkthrough

- `TestCollectAfterDrop` stocks the desk first, so the wait path never runs and every case passes with the bug in place — which is how this reaches production.
- `TestCollectorWaitsForParcel` forces the empty path: the worker unlocks, calls `Wait`, and the run dies with `fatal error: sync: unlock of unlocked mutex`.
- The `Waiting` gauge is incremented under the mutex, so the bounded spin cannot mistake "about to park" for "parked" — the `Drop` always lands after the worker is genuinely waiting.
- `TestManyCollectorsManyParcels` parks 16 workers before any drop and then checks every parcel is collected exactly once.

## Pitfalls

- `Unlock` / `Wait` / `Lock` around the wait — the bug here, fatal and lost-wake-up-prone at once.
- Sampling the predicate into a local (`empty := …`) and looping on the stale copy: the state can change under you.
- Using a different mutex for the `Cond` than the one guarding the state — the predicate is then evaluated unprotected.
- Replacing `Cond` with a channel hand-off is a legitimate redesign, but not what "fix the one defect" asks for.
