# The Pool Hands The Same Bytes To Two Callers

## Intuition

`Put` is a publication: the buffer becomes available to every other caller of `Get`. Returning a slice of that same buffer means the caller and the pool both believe they own it, and the next `Encode` writes over the previous caller's result.

## Approach

1. Copy the rendered bytes out before the buffer goes back.

## Solution

```go
out := append([]byte(nil), buf...)
```

`bytes.Clone(buf)` is the same. Note the order matters as much as the copy: the copy must happen before `Put`, because after `Put` another goroutine may already be appending into it.

## Walkthrough

Sequentially, the second `Encode` gets the same buffer back from the pool, truncates it to zero length and writes `b:2` over the bytes the first caller is still holding — so `first` reads `b:2`. Concurrently it is a genuine data race: two goroutines writing the same array with no synchronisation, which `-race` reports.

The allocation budget stays at one: the copy the caller keeps. The pooled buffer's capacity is still recycled, which is what the pool was for — the copy is exactly sized, while the buffer that did the appending keeps its room to grow.

## Pitfalls

- Copying after `Put`, which is the same race with a smaller window.
- Returning a `string(buf)` and thinking it is unsafe — that conversion copies, so it is fine; it is the `[]byte` view that aliases.
- Putting back a buffer that grew enormous on one outlier record, pinning that capacity in the pool.
