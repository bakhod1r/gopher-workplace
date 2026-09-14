# Graceful Shutdown Latch

## Intuition

Graceful shutdown looks like two problems and is really one invariant: **every request is either refused or completed, never abandoned**. Hold that in mind and the design falls out.

To refuse cheaply, admission is gated by an `atomic.Bool` — a per-request check that costs a single load. To wait for completion you need a condition variable, because "block until this counter hits zero" cannot be expressed with an atomic. And to make the two agree, the flag is *set under the same mutex that guards the counter*. That is the whole trick: at the instant `Drain` flips the flag it holds the lock, so every `Enter` in the world is either already counted in `inflight` or has not yet tested the flag. There is no third case, and therefore no request that is both admitted and forgotten.

## Approach

1. `NewLatch`: allocate, `l.cond = sync.NewCond(&l.mu)`.
2. `Enter`: `Lock`/`defer Unlock`; if `l.draining.Load()`, count a refusal and return `false`; else `inflight++`, update `peak`, `admitted.Add(1)`, return `true`.
3. `Exit`: `Lock`/`defer Unlock`; return early if `inflight == 0`; `inflight--`; `completed.Add(1)`; `if l.inflight == 0 { l.cond.Broadcast() }`.
4. `Drain`: `Lock`/`defer Unlock`; `l.draining.Store(true)`; `for l.inflight > 0 { l.cond.Wait() }`; return `l.completed.Load()`.

## Solution

```go
func NewLatch() *Latch {
	l := &Latch{}
	l.cond = sync.NewCond(&l.mu)
	return l
}

func (l *Latch) Enter() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.draining.Load() {
		l.refused.Add(1)
		return false
	}
	l.inflight++
	if l.inflight > l.peak {
		l.peak = l.inflight
	}
	l.admitted.Add(1)
	return true
}

func (l *Latch) Exit() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.inflight == 0 {
		return
	}
	l.inflight--
	l.completed.Add(1)
	if l.inflight == 0 {
		l.cond.Broadcast()
	}
}

func (l *Latch) Drain() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.draining.Store(true)
	for l.inflight > 0 {
		l.cond.Wait()
	}
	return l.completed.Load()
}
```

## Walkthrough

`TestLatchDrainWaitsForInflight` traces the contract precisely:

- One request enters; `inflight == 1`.
- A goroutine calls `Drain`. It takes the mutex, sets the flag, sees `inflight > 0`, and parks in `Wait` — which releases the mutex, so the rest of the system keeps running.
- The test spins until `Draining()` is true, then calls `Enter`: the flag is set, so it is refused. It also checks the `drained` channel is still empty — `Drain` has not returned, because the request is still running.
- `Exit` decrements to zero and broadcasts. `Drain` wakes, re-tests `inflight > 0` (now false), leaves the loop, and returns 1.

In the shutdown test, forty goroutines run thirty request cycles each while `Drain` runs concurrently. Some requests are admitted, the rest are refused, and the final assertion is the invariant itself: `admitted + refused == 1200`, and `Completed() == Admitted()`. Nothing vanished.

`Peak()` in `TestLatchNoWorkLost` reaches exactly 32 because all thirty-two goroutines are held inside the latch simultaneously — proof the counter tracks true concurrency rather than a serialised trickle.

## Pitfalls

- **Setting the draining flag outside the mutex.** A request can read `false`, get descheduled, and increment `inflight` *after* `Drain` observed zero — a request admitted to a latch that already returned. The whole point of the design is gone.
- **`if l.inflight > 0 { l.cond.Wait() }`.** One spurious or early wake-up and `Drain` returns with requests still running.
- **Broadcasting on every `Exit`.** Harmless but noisy; only the transition to zero can satisfy the waiter.
- **Letting `Exit` drive `inflight` negative.** `Drain` then waits forever, because `inflight > 0` is false but the count is meaningless — or worse, returns while work is live.
- **Making `inflight` an `atomic.Int64` and dropping the mutex.** You can decrement atomically, but you cannot *wait* on it without spinning, and `Enter`'s flag-check-then-increment stops being atomic.
- **Blocking a second `Drain`.** Shutdown paths get called from several places; the second caller must find `inflight == 0` and return, not deadlock.
- **Returning `Completed()` from outside the lock** after the loop. Read it before releasing so the number matches the state you just waited for.
