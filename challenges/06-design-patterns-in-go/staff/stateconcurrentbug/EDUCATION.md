# The Machine Two Goroutines Drove at Once

## Intuition

`Machine` carries a mutex, and `State` and `Transitions` take it. `Fire` — the only
method that *writes* `state` and `moves` — does not. A mutex protects a field only if
**every** access takes it; one unsynchronised side is enough for a data race, and here
the unsynchronised side is the writer.

There are two distinct failures underneath the one missing lock.

The first is the data race proper: concurrent read and write of `m.state` and
`m.moves` with no happens-before edge between them. That is undefined by the Go
memory model regardless of what the hardware does, and `-race` reports it with both
stacks.

The second survives even if you make each field individually atomic. A transition is
`read state → look up arc → write state`. Two goroutines that both read `a` both
resolve `a -go-> b` and both write `b`: two accepted events, one hop. The whole
sequence has to be one indivisible step, which is what a mutex held across the lookup
*and* the writes gives you and what per-field atomics do not.

## Approach

1. Take `m.mu` as the first statement of `Fire` and `defer` the unlock, so the error
   return releases it too.
2. Leave the body exactly as it is: the lookup, the rejection, the assignment and the
   increment are now all inside one critical section.
3. Do not lock inside `Fire` by calling `m.State()` — `sync.Mutex` is not reentrant
   and that self-deadlocks.

## Solution

```go
func (m *Machine) Fire(e Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	next, ok := m.transitions[m.state][e]
	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, m.state, e)
	}

	m.state = next
	m.moves++
	return nil
}
```

Imports are unchanged: `errors`, `fmt`, `maps`, `sync`.

## Walkthrough

The graded test builds a 4-state ring where every state accepts `go`, so every fire
is legal and the arithmetic is exact: 16 × 500 = 8000 transitions, and 8000 hops
around a 4-state ring end where they started.

Buggy, a representative run reported `Transitions() = 4085` — 3915 increments lost —
plus `DATA RACE` naming the read at the table lookup and the write at `m.state = next`.
The count is not stable between runs, which is the point: it is a race, and a lucky
schedule can even produce 8000. That is why the test is run under `-race`, which flags
the access pattern itself rather than waiting for it to misbehave.

Fixed, the whole transition is serialised. Goroutine 2 cannot read `m.state` between
goroutine 1's lookup and its write, so every accepted event advances the ring exactly
one place and every increment lands. `TestReadersRunAlongsideFires` then gives the
detector both sides to compare — `State`/`Transitions` under the lock, `Fire` under
the same lock — and finds nothing.

The mutex is uncontended in the common case and costs tens of nanoseconds; the map
lookup inside it dominates. Sharding or a copy-on-write table would matter only if
profiling showed this lock hot.

## Pitfalls

- Making `state` and `moves` atomics instead of locking. The race reports go away and
  the lost transitions stay: the lookup and the store are still two steps.
- Locking only around `m.state = next` and `m.moves++`. The lookup that decided `next`
  ran outside the lock, so the decision can still be based on a state another
  goroutine has already left.
- Calling `m.State()` from inside `Fire` while holding `m.mu`. `sync.Mutex` is not
  reentrant; that is an immediate self-deadlock, not a slow path.
- Using `sync.RWMutex` and taking `RLock` in `Fire` because "most of it is reading".
  Two readers proceed in parallel and the writes race exactly as before.
- Unlocking manually and forgetting the error return, leaving the mutex held forever;
  `defer` after `Lock` is the only form that survives edits.
- Copying a `Machine` value (passing it by value, or ranging over a `[]Machine`) —
  copying a `sync.Mutex` after use is broken, and `go vet` catches it.
- Concluding the code is fine because the count came out right once. Race-detector
  output is evidence; a passing count is not.
- Guarding `Fire` but leaving the `transitions` map writable elsewhere later — a
  concurrent map write is a fatal runtime throw, not a recoverable panic.
