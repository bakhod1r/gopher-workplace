# A Report That Reorders Itself

## Intuition

Sorting on one key leaves ties in whatever order they arrived in — and they arrived from a map, which is to say in a different order every run.

## Approach

1. Fall through to a name comparison when the values are equal.

## Solution

```go
slices.SortFunc(entries, func(a, b Entry) int {
	if c := cmp.Compare(b.Value, a.Value); c != 0 {
		return c
	}
	return cmp.Compare(a.Func, b.Func)
})
```

## Walkthrough

`slices.SortFunc` is explicitly not stable, so even a deterministic input order would not save the ties. With twenty equal-valued functions, "the top five" is effectively a random sample of them.

## Pitfalls

- Reaching for `slices.SortStableFunc` instead; stability preserves the *map's* random order, which is not an improvement.
- Sorting on a single key anywhere the output is compared across runs.
- Blaming profile noise for a report that reorders on identical input.
