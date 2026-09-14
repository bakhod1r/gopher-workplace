# The Bounded Latency Window Is The Largest Object On The Heap

## Intuition

`append` returns a slice whose length is at most its capacity — that is the whole point of the capacity. So `len(r.buf) > cap(r.buf)` is not a bound that is occasionally exceeded; it is a condition that is false by construction. Every sample ever recorded is appended and nothing is ever evicted.

## Approach

1. Compare the length against the configured bound, which is the ring's own policy, not the allocator's.
2. When it is exceeded, shift the retained samples down by one and cut back to the bound.

## Solution

```go
if len(r.buf) > r.capacity {
	copy(r.buf, r.buf[1:])
	r.buf = r.buf[:r.capacity]
}
```

The `copy` overlaps forwards, which is defined behaviour in Go and moves each element down one slot. After the first eviction the backing array has room to spare, so later appends write into it and the ring stops allocating.

## Walkthrough

The code contains an eviction branch, it names the right quantities, and it produces exactly the right answer for the first `capacity` samples — the whole test suite from a fixture of a handful of values passes. `TestAddDropsOldestWhenFull` is the first test to add one sample too many, and `TestStorageStaysBoundedUnderLoad` shows what that costs at production rates: two million samples retained in a window advertised as 64.

## Pitfalls

- `r.buf = r.buf[1:]` instead of copying. The length is then correct but the slice walks forward through an array that keeps being reallocated, and the evicted element stays reachable.
- Comparing against `cap(r.buf)` on a ring built with `make([]int64, 0, capacity)` and assuming the two are the same number. They agree until the first growth.
- Evicting the newest sample by cutting the tail — `Len` looks right on every dashboard while the window silently stops advancing.
