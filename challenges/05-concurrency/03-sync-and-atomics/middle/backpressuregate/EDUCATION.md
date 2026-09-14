# Hysteresis Backpressure Gate

## Intuition

A semaphore has one threshold, so its "can I proceed?" predicate is just `depth < limit`. This gate has two, which means the predicate cannot be derived from the depth alone — at a depth of 4 with `high = 6, low = 3`, the gate is open if it never filled, and shut if it did and has not yet drained to 3.

So the state is genuinely a state: a `shut` flag, set when the depth reaches `high`, cleared when it falls to `low`. Producers wait on that flag. Everything else follows the ordinary `Cond` discipline — one mutex, predicate in a `for`, and `Broadcast` when a change makes many waiters runnable at once.

## Approach

1. `NewGate`: clamp `high` up to 1, clamp `low` into `0..high`, allocate, then `g.cond = sync.NewCond(&g.mu)`.
2. `Admit`: lock; `for !g.closed && g.shut { g.cond.Wait() }`; if closed return `false`; `depth++`; track `peak`; `if g.depth >= g.high { g.shut = true }`; return `true`.
3. `Release`: lock; return if `depth == 0`; `depth--`; `if g.shut && g.depth <= g.low { g.shut = false; g.cond.Broadcast() }`.
4. `Close`: lock; return if already closed; set `closed`; `Broadcast`.

## Solution

```go
func NewGate(high, low int) *Gate {
	if high < 1 {
		high = 1
	}
	if low < 0 {
		low = 0
	}
	if low > high {
		low = high
	}
	g := &Gate{high: high, low: low}
	g.cond = sync.NewCond(&g.mu)
	return g
}

func (g *Gate) Admit() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for !g.closed && g.shut {
		g.cond.Wait()
	}
	if g.closed {
		return false
	}
	g.depth++
	if g.depth > g.peak {
		g.peak = g.depth
	}
	if g.depth >= g.high {
		g.shut = true
	}
	return true
}

func (g *Gate) Release() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.depth == 0 {
		return
	}
	g.depth--
	if g.shut && g.depth <= g.low {
		g.shut = false
		g.cond.Broadcast()
	}
}

func (g *Gate) Close() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return
	}
	g.closed = true
	g.cond.Broadcast()
}
```

## Walkthrough

`high = 6, low = 3`, forty producers looping admit/release:

- The first six `Admit` calls pass straight through. The sixth sets `shut = true`, so producer seven parks in `Wait`.
- Releases now bring the depth to 5, then 4 — neither trips the reopen condition, so nobody is woken. The gate is deliberately *not* handing out slots one at a time.
- The release that takes the depth to 3 clears `shut` and `Broadcast`s. All thirty-four parked producers wake, re-test `shut` (now false), and file through the mutex one at a time. The first three take the depth back to 6, the sixth sets `shut` again, and the rest go back to sleep on the next loop iteration.
- The depth is only ever incremented under the mutex, and only when `!shut`, so `Peak()` can never exceed 6 — which is exactly what the test asserts, with 1,200 units of work driven through six slots.

That last point is why `Broadcast` is safe here even though only three slots opened: the woken producers that lose the race simply loop and `Wait` again. `for`, not `if`, is what makes an over-broad wake-up harmless.

## Pitfalls

- **Using `depth < high` as the wait predicate** and dropping the `shut` flag. That is a plain semaphore — it reopens at every single release, and the hysteresis is gone.
- **`Signal` instead of `Broadcast` on reopen.** Draining from 6 to 3 frees three slots but wakes one producer; the pipeline runs at a third of its capacity while producers sleep.
- **`if g.shut { g.cond.Wait() }`.** After a broadcast, many producers wake and race; without the loop, more than `high` of them proceed and `Peak()` blows past the watermark.
- **Clearing `shut` unconditionally in `Release`** instead of only at `low`. Same flapping problem as the semaphore, plus a wake-up storm on every completion.
- **Letting `Release` drive `depth` negative.** The gate then "reopens" while genuinely full, and the accounting never recovers.
- **Forgetting `!g.closed` in the `Admit` predicate.** `Close` broadcasts, the producer re-tests only `shut`, finds it still true, and sleeps forever — the test hits the 30-second timeout instead of failing cleanly.
- **Building the `Cond` over a mutex that is not the gate's field**, so `Wait` releases a different lock than `Admit` holds.
