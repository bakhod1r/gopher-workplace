# Listing the Registry

## Intuition

A map is a set of keys with no order at all — Go even randomises iteration on
purpose so nobody accidentally depends on the order the runtime happens to pick.
So "list the registry" is really two steps: collect the keys, then decide an order.
Ascending is the order humans and golden tests both expect.

The second half of the contract is about the shape of the answer. `nil` and an
empty slice both have length 0 and both range zero times, but they are not the same
value, and an API that says "returns the names" is easier to use if it always
returns a real slice. Building it with `make([]string, 0, len(m))` gives that for
free, and also makes the result the caller's own — nothing in it aliases the map.

## Approach

1. Allocate `out := make([]string, 0, len(r.levels))` — non-nil even for an empty map.
2. Range the map, appending each key (for the prefix variant, only the matching ones).
3. `slices.Sort(out)`.
4. Return it.

## Solution

```go
func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.levels))
	for name := range r.levels {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

func (r *Registry) NamesWithPrefix(prefix string) []string {
	out := make([]string, 0, len(r.levels))
	for name := range r.levels {
		if strings.HasPrefix(name, prefix) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}
```

## Walkthrough

Registering `zstd, gzip, brotli, gzip-fast` leaves a four-entry map. `Names` makes a
slice with capacity 4 and length 0, ranges the map in whatever order the runtime
chose — say `gzip, zstd, gzip-fast, brotli` — and appends each one. `slices.Sort`
then rewrites it to `[brotli gzip gzip-fast zstd]`. A second call repeats the whole
thing on a fresh slice, which is why the test that clobbers `got[0]` sees the
original name again.

`NamesWithPrefix("gzip")` filters first: `gzip` and `gzip-fast` survive
`strings.HasPrefix`, and sorting orders them. `""` is a prefix of every string, so
the empty prefix degenerates to `Names`.

## Pitfalls

- Returning `slices.Sorted(maps.Keys(r.levels))`: correct order, but it collects into
  a nil slice when the map is empty, which the "empty, not nil" test rejects.
- Declaring `var out []string` and appending — same nil-when-empty problem.
- Sorting before filtering and then appending matches into a second slice: works, but
  you have sorted names you are about to throw away.
- Assuming map iteration is stable because two runs agreed; the randomisation is per
  iteration, and small maps agree often enough to fool a single test run.
- `make([]string, len(r.levels))` instead of `..., 0, len(...)`: the slice starts full
  of empty strings and `append` puts the names after them.
- Caching the sorted slice in the struct and handing the same one out each time — the
  caller's edits then land in the registry, and a later `Register` silently invalidates it.
