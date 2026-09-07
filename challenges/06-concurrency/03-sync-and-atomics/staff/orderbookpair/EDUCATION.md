# Order Book Top-of-Book Pair

## Intuition

A mutex does not make a field safe; it makes a *critical section* exclusive, and only against other goroutines that take the same mutex. A reader that skips the lock is not "reading a protected field" — it is racing, and it can land exactly between the two assignments the writer performs.

## Approach

1. Identify the invariant: bid and ask must come from the same quote.
2. It spans two words, so no per-word atomic can express it.
3. Take the same mutex in `Spread` for the duration of both reads.

## Solution

```go
func (b *Book) Spread() int64 {
	// CHANGE CODE BELOW THIS LINE
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.ask - b.bid
	// CHANGE CODE ABOVE THIS LINE
}
```

## Walkthrough

The feed alternates between `(100, 110)` and `(1_000_000, 1_000_010)`, each with a spread of 10. The buggy reader can execute between `b.bid = 1_000_000` and `b.ask = 1_000_010`, computing `110 - 1_000_000` — a spread that no quote ever had, and one the pricing engine will act on. Taking the mutex makes the pair indivisible from the reader's point of view, and the race detector goes quiet. The lock is uncontended in the common case and `Spread` still allocates nothing.

## Pitfalls

- Making `bid` and `ask` atomic individually: each read is then well-defined and the *pair* is still torn.
- Using `sync.RWMutex` and calling `RLock` in the writer: readers would exclude nobody, the same bug with more ceremony.
- Publishing the pair as an immutable struct behind `atomic.Pointer` — a genuinely better design here, and a bigger change than the one defect allows.
- Reasoning from "aligned 64-bit loads do not tear": the Go memory model, not the ISA, defines what a racing program may do.
