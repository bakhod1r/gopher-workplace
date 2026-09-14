# The Preallocated Slice Is Twice The Size And Half Empty

## Intuition

`make([]string, len(entries))` creates a slice that is already full — of zero values. `append` adds after those, so the result is `n` empty strings followed by `n` names, and the append crosses the reserved capacity part way through and reallocates.

## Approach

1. Reserve capacity without length.

## Solution

```go
out := make([]string, 0, len(entries))
```

Indexing instead of appending is the other correct pairing: keep `make([]string, len(entries))` and write `out[i] = e.Name`. Pick one and make the loop match it.

## Walkthrough

For two entries the buggy version returns `["", "", "a", "b"]` — the correctness test catches it immediately, but in real code the empty leading rows are often filtered out downstream and only the allocation cost remains visible. `AllocsPerRun` at 4096 entries is what pins the performance half of the contract: one allocation for the reservation, none for growth.

The capacity assertion matters too: a version that "fixes" this by appending to a `nil` slice is correct and allocates several times as it grows, which the alloc test rejects.

## Pitfalls

- Mixing the two styles: preallocating length *and* indexing with a counter you forget to advance.
- Sizing from the wrong input when the output is filtered — reserve the upper bound, then let length tell the truth.
- Assuming one `make` means one allocation when the element type also allocates; here the strings are shared with the entries, so it does.
