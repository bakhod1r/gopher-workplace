# Drain Signal

## Intuition

Choosing between `Signal` and `Broadcast` is not an optimisation; it is a statement about how many waiters the state change makes eligible.

Here the state change is terminal: `inflight` reaches zero and, during shutdown, never rises again. Every waiter's predicate becomes false simultaneously. `Signal` wakes one of them, that one returns, and nobody ever signals again — the remaining three subsystems are parked for the life of the process. The symptom is a shutdown that hangs until the orchestrator kills the container, which then looks like a slow-shutdown problem rather than a lost wake-up.

## Approach

1. Read the waiters' predicate: `for d.inflight > 0`.
2. Ask how many waiters `inflight == 0` satisfies: all of them.
3. Use `Broadcast`.

## Solution

```go
func (d *Drain) Done() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.inflight--
	if d.inflight > 0 {
		return
	}
	d.cond.Broadcast()
}
```

## Walkthrough

- `TestInflight` and `TestWaitReturnsWhenAlreadyDrained` pass with the bug: neither has more than one waiter parked at the moment of the transition.
- `TestEverySubsystemIsReleased` parks four waiters — confirmed via the `Waiting` gauge with a bounded spin — then retires two requests. The intermediate `Inflight() == 1` assertion proves the early return is respected.
- With `Signal`, one subsystem is released and the test reports `only 1 of 4 subsystems were released; 3 still waiting`.
- The gauge is updated under the mutex `Wait` releases inside `cond.Wait`, so the test can never fire the broadcast before the waiters are genuinely parked.

## Pitfalls

- `Signal` on a terminal condition — the bug. It is correct only for hand-offs of a single resource.
- Broadcasting on every `Done` rather than only at zero: harmless for correctness (the loop re-checks) but it wakes every subsystem on every request completion.
- Signalling without holding the lock while the predicate changes under it — the classic lost wake-up.
- Replacing the whole thing with a `sync.WaitGroup` and then calling `Add` after `Wait` has started, which is exactly what `WaitGroup` forbids.
