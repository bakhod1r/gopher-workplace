# The Cached Total Stops Tracking The Data

## Intuition

`cached` claims the stored total still matches the data. `Set` changes the data and leaves the claim standing, so every later read is served a total computed from a state that no longer exists.

## Approach

1. Clear the flag in `Set`, exactly as `Delete` does.

## Solution

```go
s.cached = false
```

## Walkthrough

`Set("a",1)` then `Total()` gives 1 and marks the cache valid. `Set("a",5)` overwrites the cost but leaves `cached` true, so `Total()` returns the stale 1 forever. The bug is invisible until someone reads before a write — a fresh store read only after all its writes behaves perfectly, which is exactly how this passes a naive test.

The structural fix is stronger than the one-line one: give the type a single private mutator that both `Set` and `Delete` call, so the invalidation cannot be forgotten by whoever adds the third writer.

## Pitfalls

- Recomputing eagerly inside `Set`, which turns a burst of writes into a burst of full recomputations.
- Invalidating only when the value actually changed, then getting the comparison wrong for the zero value.
- Caching in a struct read from several goroutines with no synchronisation; the staleness bug becomes a data race.
