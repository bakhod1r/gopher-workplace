# Egress Byte Ledger

## Intuition

`l.bytes += n` reads as one step and executes as three: load the word, add, store it back. Two goroutines that interleave those steps both start from the same old value, and one of the two additions vanishes. No amount of alignment or word size prevents it — the problem is the read-modify-write, not the load or the store.

## Approach

1. Note that `Total` reads with `atomic.LoadInt64`, so the field is already part of an atomic protocol.
2. `Add` breaks it with a plain accumulate.
3. Replace it with `atomic.AddInt64(&l.bytes, n)`.

## Solution

```go
func (l *Ledger) Add(n int64) {
	l.requests.Add(1)
	// CHANGE CODE BELOW THIS LINE
	atomic.AddInt64(&l.bytes, n)
	// CHANGE CODE ABOVE THIS LINE
}
```

## Walkthrough

With sixteen goroutines each adding 8 bytes 6_250 times, the request counter — a real atomic — reports 100_000, while the byte total comes back short by however many read-modify-writes overlapped. The two numbers disagree, which is exactly how this class of bug is caught in production: a derived ratio drifts. `-race` also reports the plain write against the atomic load in `Total`. `atomic.AddInt64` makes the accumulate a single indivisible operation, costs no allocation, and keeps the two counters consistent.

## Pitfalls

- Guarding `Add` with a mutex while `Total` still uses `atomic.LoadInt64`: the two do not pair, and the race stands.
- Switching to `atomic.Int64` for the field but leaving `+=` on a copy — the operation, not the type, is what must be atomic.
- Assuming the loss is negligible: it is proportional to contention, so it grows exactly when the traffic is worth the most.
- Reading `Requests` and `Total` as a consistent pair; they are two atomics, so a snapshot of both still needs a lock or a single struct pointer.
