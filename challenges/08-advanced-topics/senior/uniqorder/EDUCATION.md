# Deduplicate But Keep The Order

## Intuition

Order is preserved for free if you never move anything: walk the input once and append the first time you meet each value. The map exists only to answer that question in constant time.

## Approach

1. Return nil for an empty input.
2. `make` the seen map and the output slice with capacity `len(in)`.
3. For each element, skip it if it is in the map; otherwise record it and append.

## Solution

```go
// Unique returns the elements of in with later duplicates removed,
// preserving first-seen order.
//
// The seen set and the result are both sized from the input, so a run over a
// large slice does not repeatedly grow either one.
//
// Examples:
//
// 	Unique([]string{"b", "a", "b"}) => []string{"b", "a"}
func Unique(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
```

## Walkthrough

Using `struct{}` as the map's value type means the buckets carry no payload, so the set costs roughly what the keys alone would.

## Pitfalls

- Checking membership with `seen[s] == true` on a `map[string]bool`, which cannot distinguish a stored false — and costs a byte per entry.
- Sorting first, which is faster asymptotically but discards the order the task requires.
- Scanning the output slice for each element, which is quadratic and the reason the original timed out.
