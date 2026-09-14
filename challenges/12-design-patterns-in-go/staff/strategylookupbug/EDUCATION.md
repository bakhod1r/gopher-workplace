# Resolving Per Field

## Intuition

Choosing the strategy is a property of the *record*. Doing it inside the field loop
repeats it N times, and the repeat is not free: `strings.ToLower(" Name ")` has an
upper-case letter to fold, so it allocates a new string on every iteration. The map
lookup after it is cheap; the key construction is the cost.

`strings.TrimSpace` does not allocate — it reslices — which is why the count comes
out at exactly one per field plus one for the result slice.

## Approach

1. Hoist the key construction and the map lookup above the loop.
2. Keep `ok` in scope so the unknown-kind branch behaves as before.
3. Leave the loop doing only per-field work.

## Solution

```go
func Normalise(r Record) []string {
	key := strings.ToLower(strings.TrimSpace(r.Kind))
	t, ok := Registry[key]
	out := make([]string, 0, len(r.Fields))
	for _, f := range r.Fields {
		if !ok {
			out = append(out, f)
			continue
		}
		out = append(out, t(f))
	}
	return out
}
```

Hoisting the `ok` check entirely — returning `slices.Clone(r.Fields)` for an unknown
kind — is also fine and slightly faster, as long as the result still owns its memory.

## Walkthrough

At 2048 fields the buggy version reports 2049 allocations: one `ToLower` result per
iteration, plus the output slice. After the hoist, `ToLower` runs once and the count
drops to 2 — and to 1 whenever the header is already lower-case, because `ToLower`
returns its input unchanged in that case.

Note what did *not* change: the strategy is still selected at run time from a map,
so new kinds are still a registry entry rather than a code change.

## Pitfalls

- Caching the resolved transform in a package-level map keyed by kind: a second map
  lookup to avoid a first one, and now shared mutable state.
- Normalising `Kind` at parse time and calling the loop fixed — true, but this
  function is exported and must hold on its own.
- Dropping the case folding to "remove the allocation", which breaks `" Email "`.
- Returning `r.Fields` directly for an unknown kind: no allocation, but the caller
  now aliases the record's slice.
- Measuring with an already-lower-case kind, where `ToLower` allocates nothing and
  the bug is invisible.
