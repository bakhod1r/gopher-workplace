# The Recursion That Doubled Its Own Cost

## Intuition

Cumulative time answers a yes/no question per sample: was this function anywhere on the stack? The buggy loop answers a how-many question instead, adding the sample's whole duration once for every frame bearing that name. On a flat stack the two answers agree, because every name appears once. On a recursive stack they diverge by exactly the recursion depth.

## Approach

1. Per sample, remember which function names have already been credited.
2. Add the sample's time only on the first frame with a given name.
3. Reset that memory for the next sample — the dedupe is per stack, not per profile.

## Solution

```go
for _, s := range samples {
	seen := make(map[string]bool, len(s.Stack))
	for _, fn := range s.Stack {
		if seen[fn] {
			continue
		}
		seen[fn] = true
		out[fn] += s.Nanos
	}
}
```

## Walkthrough

Take the scale test: 20000 samples, each a stack of 64 `parse` frames on top of `main`, 3ns per sample. The correct cumulative time for `parse` is 20000 × 3 = 60000ns. The buggy loop credits `parse` once per frame, so it reports 20000 × 64 × 3 = 3840000ns — 64× the truth, and 64× larger than the profile's own total of 60000ns. `main` appears once per stack, so it reports 60000 either way, which is why the flat-stack test passes with the bug present.

## Pitfalls

- Deduplicating across the whole profile (one `seen` map outside the sample loop): two different samples through the same function would then be counted once, and every cumulative total collapses to a single sample's duration.
- Comparing only against the immediately preceding frame: `a → b → a` on one stack still double-counts `a`, because the repeats are not adjacent.
- Dividing the result by the recursion depth afterwards: that scales `main` down too, and there is no single depth once several functions recurse at different rates.
