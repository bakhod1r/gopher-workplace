# Lock-Free Circuit Breaker State

## Intuition

Read-modify-write on shared state has two shapes. `Add` is unconditional: everyone's increment lands, order does not matter. `CompareAndSwap` is conditional: "if this word is still what I read, change it — and tell me whether I was the one who changed it."

The breaker needs both. The failure count is an `Add`: every failure counts. The state transitions are CAS: a hundred goroutines can all see the threshold crossed, but only one may perform the `Closed → Open` edge, and only that one may count a trip. Same for the probe slot — `Open → HalfOpen` is an election with exactly one winner, decided by the hardware, with no lock in sight.

## Approach

1. `Fail`: first try `HalfOpen → Open`. If it succeeds, this call was the failed trial call; report `Open` and stop.
2. Otherwise `n := failures.Add(1)`. If `n >= threshold`, try `Closed → Open`; the winner bumps `trips` and returns `Open`.
3. Neither CAS won means the state is unchanged — return a fresh `state.Load()`.
4. `Succeed`: attempt `HalfOpen → Closed` (ignore the result — in `Closed` it is a no-op), then `failures.Store(0)`, and return the current state.
5. `Probe`: return the `Open → HalfOpen` CAS result directly.

## Solution

```go
func (b *Breaker) Fail() State {
	if b.state.CompareAndSwap(int64(HalfOpen), int64(Open)) {
		return Open
	}
	n := b.failures.Add(1)
	if n >= b.threshold && b.state.CompareAndSwap(int64(Closed), int64(Open)) {
		b.trips.Add(1)
		return Open
	}
	return State(b.state.Load())
}

func (b *Breaker) Succeed() State {
	b.state.CompareAndSwap(int64(HalfOpen), int64(Closed))
	b.failures.Store(0)
	return State(b.state.Load())
}

func (b *Breaker) Probe() bool {
	return b.state.CompareAndSwap(int64(Open), int64(HalfOpen))
}
```

## Walkthrough

Threshold 8, sixty-four goroutines calling `Fail` at once:

- All sixty-four run `failures.Add(1)`, so the count ends at exactly 64 — `Add` never loses an increment.
- Fifty-seven of them see `n >= 8` and attempt `Closed → Open`. The first to reach the CAS instruction wins; the other fifty-six read `Open`, so their compare fails and returns `false`.
- Only the winner reaches `trips.Add(1)`. `Trips() == 1`, which is the whole point: one outage, one alert, not fifty-seven.

Thirty-two goroutines calling `Probe` on an open breaker: the CPU serialises the CAS on the cache line, one sees `Open` and installs `HalfOpen`, the rest compare against `Open`, find `HalfOpen`, and return `false`. Exactly one trial request is sent downstream.

## Pitfalls

- **`if b.state.Load() == Closed { b.state.Store(Open); b.trips.Add(1) }`** — a check-then-act on two separate atomic operations. Every goroutine can pass the check before any of them stores, and you count many trips for one outage. This is the bug the `Trips() == 1` test exists to catch.
- **A plain `int64` field with `b.state++`.** It compiles, it usually "works", and `-race` fails the build the moment two goroutines touch it.
- **Mixing atomic and non-atomic access** to the same field — one plain read is enough to make the whole thing a data race.
- **Forgetting the HalfOpen case in `Fail`,** so the trial call's failure increments the counter and leaves the breaker half-open, sending trial after trial to a dead dependency.
- **Copying the `Breaker`** (passing it by value): `atomic.Int64` contains a `noCopy` marker and `go vet` rejects it; the copy would also carry a stale state.
- **Assuming CAS retries for you.** It does not — it reports failure and you decide. Here, failure means "someone else already did it", which is the correct outcome and needs no loop.
