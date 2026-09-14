# Give The Memory Back

## Intuition

The bucket array is sized by the map's high-water mark, not its current contents. Nothing in the map API shrinks it, so reclaiming means building a new map and dropping the reference to the old one.

## Approach

1. Return a fresh empty map when `m` is nil.
2. Return `m` unchanged when `len(m) >= threshold`.
3. Otherwise `make` a map sized `len(m)`, `maps.Copy` into it, and return it.

## Solution

```go
import "maps"

// threshold is the number of entries below which a map is small enough
// that rebuilding it is always cheap.
const threshold = 1024

// Compact returns a map holding the same entries, rebuilt into fresh
// buckets when the old map is mostly empty.
//
// A Go map never releases the buckets it grew into, so a map that once held
// a million entries still holds that memory after they are deleted. Rebuilding
// is the only way to reclaim it.
//
// Examples:
//
// 	a map grown to 1e6 and emptied to 3 entries => a new small map
func Compact(m map[string]int) map[string]int {
	if m == nil {
		return map[string]int{}
	}
	if len(m) >= threshold {
		return m
	}
	out := make(map[string]int, len(m))
	maps.Copy(out, m)
	return out
}
```

## Walkthrough

The test writes a probe key into the result and checks whether it shows up in the original — the only reliable way to tell a rebuilt map from the same one, since the two are indistinguishable by contents.

## Pitfalls

- Calling `clear(m)` and re-inserting, which reuses the same oversized buckets and reclaims nothing.
- Rebuilding unconditionally, which makes every call O(n) even when there is nothing to reclaim.
- Returning nil for a nil input, which panics the caller's first write.
