# Shallow Clone

## Intuition

`clone := *b` copies the struct, and that is exactly three fields: a `string`, a
slice header, and a map reference. The string is genuinely duplicated. The other two
are handles to memory that is **not** duplicated, so every clone points at the
template's array and the template's map.

The map is the loud failure: `Env` on any clone writes into the shared map, so
siblings overwrite each other and concurrent workers race. The slice is the quiet
one — `Stage` on a clone appends to a shared array only while there is spare
capacity, which is why it can pass in one test and corrupt data in another.

## Approach

1. Start from the shallow copy — it handles the scalars correctly.
2. Replace the slice with a fresh copy of its contents.
3. Replace the map with a fresh map of its entries.
4. Because the clone owns both, cloning a clone is automatically independent too.

## Solution

```go
func (b *Builder) Clone() *Builder {
	clone := *b
	clone.stages = append([]string(nil), b.stages...)
	clone.env = make(map[string]string, len(b.env))
	for k, v := range b.env {
		clone.env[k] = v
	}
	return &clone
}
```

`maps.Clone` and `slices.Clone` express the same thing; note `maps.Clone(nil)`
returns `nil`, which `Env` already tolerates by lazily allocating.

## Walkthrough

With the bug, 16 workers all call `Env("WORKER", tag)` on the same map: the race
detector reports concurrent writes, and each worker then reads back whichever value
landed last. `TestSiblingClonesAreIndependent` shows the same failure
deterministically with two clones and no goroutines.

With the fix, each clone allocates its own array and map before any worker touches
it, so the template is only ever read after start-up — which is what makes the
lock-free design legal in the first place.

## Pitfalls

- Deep-copying only the map (or only the slice) — both are reference-shaped.
- `clone.stages = b.stages[:len(b.stages):len(b.stages)]`: the full-slice expression
  forces the next `append` to allocate, so writes no longer leak — but the two
  builders still share the existing elements, and anything that assigns into
  `stages[i]` still corrupts the template.
- Guarding `Clone` with a mutex: it silences the detector's report on the clone step
  while the clones keep sharing one map afterwards.
- Deep-copying in `Build` instead of `Clone`. `Build` already does that, and it does
  not help — the corruption happens between clone and build.
- Assuming a passing non-concurrent test proves isolation.
