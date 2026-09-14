# Adding Milliseconds To Microseconds

## Intuition

Two histograms are addable only if bucket *i* means the same thing in both. That is a statement about the edges, not about how many of them there are.

## Approach

1. Compare the bounds elementwise.

## Solution

```go
if !slices.Equal(a.Bounds, b.Bounds) {
	return Hist{}, false
}
```

## Walkthrough

A millisecond histogram and a microsecond one both have three bounds, so the length check passes and the counts are added — producing a histogram whose first bucket claims to hold everything under 1ms *and* everything under 1µs. Nothing downstream can detect this.

## Pitfalls

- Length checks standing in for content checks anywhere two structures must agree.
- Comparing float bounds with a tolerance "to be safe", which reintroduces the same class of bug.
- Merging metrics from services that were never configured with the same bucket layout.
