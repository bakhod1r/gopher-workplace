# The Aggregator That Allocates Per Call

## Intuition

`NewAggregator` allocates `a.sums` once and never touches it again. `Aggregate` builds a brand new `[]int64` every call, so the aggregator is a plain allocator with a field it ignores. The fix is to fold into the field and zero it first — reuse of storage is exactly "same memory, fresh contents".

## Approach

1. Take the scratch slice the aggregator already owns instead of making a new one.
2. Zero it with `clear`, because last call's totals are still in it.
3. Leave the fold loop and the return alone: the documented contract already says the result is a view valid until the next call.

## Solution

```go
sums := a.sums
clear(sums)
```

## Walkthrough

With the bug, `NewAggregator(64)` allocates 64 buckets and then every `Aggregate` allocates 64 more. `testing.AllocsPerRun(200, ...)` over a warm aggregator reports 1 — one 512-byte allocation per call, which at the ingest rate is the top line of the heap profile. It also breaks the documented aliasing contract: `&first[0] != &second[0]`, so any caller that took the fast path and kept the view is reading a slice nobody writes to any more.

With the fix, `sums` is the same backing array every call. `clear(sums)` sets all 64 entries to 0 in one runtime memclr, then the fold runs as before. `AllocsPerRun` reports 0 at n=1024 and at n=100000, and the correctness tests are unchanged: `[{0,100},{1,100}]` followed by `[{0,1}]` still gives `[1 0]`, because the clear happened.

## Pitfalls

- `sums := a.sums[:0]` then appending: that reallocates as soon as the append passes the capacity you sliced away, and the bucket indices no longer line up.
- Dropping the `clear`: `AllocsPerRun` goes to 0 and the second-batch test starts reporting `[101 100]` — the previous batch's totals leak into the next one.
- `a.sums = make([]int64, a.n)` inside `Aggregate`: it stores the slice on the aggregator, which looks like reuse, but it still allocates once per call.
