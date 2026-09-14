# The Fixed-Size Ring That Grows

## Intuition

`NewRing(n)` calls `make([]int64, n)` — length n, not capacity n with length zero. Those n slots exist and are zero. `append` therefore does not fill them; it adds an (n+1)th element and keeps going, doubling the backing array as it does. Two things break at once: memory grows with the number of pushes, and every reader — `Snapshot`, `Newest` — indexes modulo `size`, so it reads the untouched zeros at the front while the real samples pile up past the window.

## Approach

1. Compute the write slot from the monotonic counter: `r.count % int64(r.size)`.
2. Assign the sample into that slot instead of appending.
3. Leave `r.count++` where it is, outside the markers, so the slot advances once per push.

## Solution

```go
r.buf[r.count%int64(r.size)] = v
```

## Walkthrough

`TestSnapshotKeepsNewest` builds a 3-slot ring and pushes 1, 2, 3, 4. With the bug, `buf` becomes `[0 0 0 1 2 3 4]`; `Len` is still 3 because it is derived from the counter, `start` is 1, and `Snapshot` reads slots 1, 2, 0 — `[0 0 0]`. With the fix, push 4 lands in slot `3 % 3 = 0`, leaving `[4 2 3]`, and `Snapshot` reads slots 1, 2, 0 as `[2 3 4]`. At scale the difference is starker: after 100000 pushes the buggy ring holds a 131072-element array whose first 128 entries are zero, while the fixed ring still reports `Cap` = 128 and `Newest` = 199998.

## Pitfalls

- `r.buf = append(r.buf[:0], v)` "resets" the ring, so `Len` and `Snapshot` disagree and every earlier sample is lost.
- Trimming after appending — `if len(r.buf) > r.size { r.buf = r.buf[1:] }` — keeps the right values but re-slices forward through an ever-growing array, so the memory is still never reused and `Cap` still climbs.
- Indexing with `r.count-1` : the counter is incremented after the write, so the slot for the sample being pushed is `r.count`, and an off-by-one here makes `Newest` return the previous sample.
