# Heartbeat Clock

## Intuition

"Atomic variable" is a misleading phrase in Go's `sync/atomic` model. There are no atomic *variables*, only atomic *operations*. A field is safe exactly when every access to it — every read and every write, in every function — goes through the atomic API. One ordinary read is enough to make the whole thing a data race, and `go test -race` will say so.

The read is not merely a formality either. `atomic.LoadInt64` carries the memory ordering that pairs with the writer's `AddInt64`; a plain read has no such guarantee, and on a weakly ordered CPU it may observe a stale word indefinitely.

## Approach

1. Find every access to the field, not just the ones near the bug.
2. `Beat` writes with `atomic.AddInt64` — so `Beats` must read with `atomic.LoadInt64`.
3. `Missed` is already the model to copy: same field kind, same protocol.

## Solution

```go
func (m *Monitor) Beats() int64 {
	return atomic.LoadInt64(&m.beats)
}
```

## Walkthrough

- Every case in `TestCounters` passes with the bug: with one goroutine there is nothing to race against, and the plain read returns the right number.
- `TestHealthEndpointReadsWhileFleetBeats` runs 16 beating workers against 4 polling readers. The detector reports a read at `Beats` racing with a write at `Beat`, and the run fails.
- The final assertion (`16 × 500 == 8000`) is checked after `wg.Wait()`, so the fixed version is exact rather than merely race-free.
- `Healthy` composes the two accessors instead of reading the fields itself — the reason there is only one place to fix.

## Pitfalls

- Believing an aligned 64-bit read "cannot tear" and is therefore fine: tearing is not the only hazard, and the race detector is not consulted about your CPU.
- Using `atomic.Int64` for one counter and plain `int64` for its neighbour — the inconsistency is what invites the next bug.
- Adding a mutex to the read side only: that does not synchronise with the atomic writers at all.
- Reading the field directly in a `String` or debug method — a data race is a data race, even in code you think never runs.
