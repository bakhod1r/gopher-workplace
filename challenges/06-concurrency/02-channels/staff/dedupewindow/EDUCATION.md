# Dedupe Window

## Intuition

The planted stage remembers exactly one id, which makes it a window of size one no matter what `window` says. It suppresses `a a` and forwards `a b a` — and `a b a` is the shape a retry actually has, because the broker had other messages in flight when it re-sent.

A real window needs two structures working together. A ring of the last `window` forwarded ids bounds the memory: writing into it evicts the oldest entry, so the stage's footprint never depends on the length of the stream. A map from id to count makes the membership test O(1), and it has to be kept in step with the ring — whatever the ring evicts must be decremented out of the map, or the map grows forever and the "window" is unbounded after all.

The count (rather than a plain `bool`) matters when the same id legitimately re-enters the ring after having fallen out of it.

## Approach

1. Keep a ring of `window` ids and a map of the ids currently in it.
2. Suppress an id that is in the map.
3. Otherwise evict the ring slot being overwritten, insert the new id, advance, and forward.

## Solution

```go
// The last `window` forwarded ids, as a ring plus a set to look them up in.
ring := make([]string, window)
recent := make(map[string]int, window)
next := 0

for id := range in {
	if recent[id] > 0 {
		continue
	}

	if window > 0 {
		if evicted := ring[next]; evicted != "" {
			if recent[evicted]--; recent[evicted] <= 0 {
				delete(recent, evicted)
			}
		}
		ring[next] = id
		recent[id]++
		next = (next + 1) % window
	}

	out <- id
}
```

## Walkthrough

- `no_repeats` and `adjacent` pass with the bug: a one-id memory handles exactly those two cases.
- `interleaved` is the smallest discriminator — `a b a c a` — and it is the pattern every real retry follows.
- `outside_window` and `TestWindowIsBounded` force the eviction: an id that has fallen out must be forwarded again, which rules out "remember everything".
- `TestRetriesInterleavedWithTraffic` is the production shape at scale, with each retry three messages behind its original.
- `TestLongStreamLeavesNothingRunning` pushes 200_000 ids through and settles the goroutine count.
- Guarding on `window > 0` keeps a zero window from panicking on the modulo.

## Pitfalls

- A one-value memory standing in for a window — the defect here.
- A map with no eviction: correct suppression, unbounded memory — the failure mode is an OOM hours later.
- Evicting from the ring without decrementing the map: the id is remembered forever and its later copies are silently dropped.
- A `bool` instead of a count: an id that appears twice inside one window is deleted from the set by the first eviction, and the second copy leaks a stale ring entry.
