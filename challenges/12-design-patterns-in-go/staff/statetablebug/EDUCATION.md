# The Table Rebuilt On Every Packet

## Intuition

`New` already builds `m.index`, the `From → Event → To` map that answers exactly the
question `Fire` asks. `Fire` ignores it and rebuilds the current state's row from
`m.arcs` on every single event.

Two costs follow. The obvious one is allocation: `make(map[Event]State, len(m.arcs))`
sizes the row for the *whole* table, so the map header and its buckets are allocated
per call, and the count grows as the table does — three allocations at 16 states, five
at 512, 82 KB per call. The quieter one is the O(arcs) scan wrapped around an O(1)
question, which is why the profile tracks table size rather than packet rate.

The table is immutable after construction. Anything derived from it is derived data,
and derived data whose inputs never change belongs to the constructor. That is the
whole fix.

## Approach

1. Delete the per-call rebuild.
2. Index `m.index[m.state][e]` directly — one map lookup into a nil-safe inner map.
3. Leave the error path and the assignment alone; they are already outside the
   markers and already correct.

## Solution

```go
func (m *Machine) Fire(e Event) error {
	next, ok := m.index[m.state][e]

	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, m.state, e)
	}
	m.state = next
	return nil
}
```

The `slices` import stays — `New` still clones the caller's arcs.

## Walkthrough

`m.index[m.state]` on a state with no arcs returns a nil map, and indexing a nil map is
legal in Go: it yields the zero value with `ok == false`. So `TestUnknownState` and
`TestEmptyTable` need no extra guard, and the two-level lookup collapses to a single
expression with no branch.

Duplicate precedence survives because `New` already implements it: it writes
`row[t.Event]` only when the key is absent, walking the arcs in order, so the first of
two identical arcs wins — the same rule the per-call rebuild applied.

Measured here on an M4 Pro, 512 states:

| | ns/op | B/op | allocs/op |
|---|---|---|---|
| rebuilt per event | 8284 | 82000 | 5 |
| indexed once | 24.1 | 0 | 0 |

`TestFireDoesNotAllocate` demands 0 at both 16 and 512 states, and `TestFireCostIsFlat`
demands that the 512-state figure not exceed the 16-state one. Two sizes matter: a
single small measurement would let a constant-but-nonzero cost, or a cheap rebuild of a
tiny row, slip past. The buggy version fails both — 3 versus 5 allocations is exactly
the scaling the second test names.

## Pitfalls

- Caching the last row in a field and invalidating on state change. It works, adds a
  field and an invalidation rule, and buys nothing over indexing once.
- Building the index lazily inside `Fire` behind a `sync.Once` or a nil check. The
  first call still allocates the whole index on the hot path, and the machine acquires
  mutable state it did not have.
- Keeping `make(map...)` but sizing it smaller. Fewer bucket allocations, still not
  zero, and still O(arcs) to fill.
- Reusing one scratch map across calls with `clear()`. Zero *new* allocations, but the
  scan is still O(arcs), and the machine stops being safe to fire from two goroutines.
- Scanning `m.arcs` with `slices.IndexFunc` instead of building a map: it does reach
  zero allocations, and it keeps the linear cost the second test measures.
- Rewriting the duplicate rule to "last wins" while optimising —
  `TestFirstDuplicateArcWins` catches it, and a config file's later override should
  not silently change meaning.
- Trusting a benchmark on the fixture in front of you. A 3-arc table hides a linear
  cost entirely; the dial exists because the production table has hundreds.
- Reading `0 allocs/op` as "no work". The remaining 24 ns is two hashes of a string
  key — real, and the floor for this design.
