# Every Profile Says All The Time Is In malloc

## Intuition

A cache key has to carry exactly the fields that distinguish two entries. Keying on the name alone makes every `malloc`, `init`, `String` or `Read` in the process one symbol; keying on the offset as well would split one function into a separate symbol per call site. Module plus name is the identity the rest of the profiler already assumes.

## Approach

1. Put both identifying fields in the key.
2. Leave the offset out — it varies inside a single function.

## Solution

```go
func keyFor(s Symbol) cacheKey {
	return cacheKey{module: s.Module, name: s.Name}
}
```

`cacheKey` is a comparable struct, so the map compares both strings directly and a hit builds nothing on the heap.

## Walkthrough

The buggy key is stable, cheap, and correct for every symbol whose name happens to be unique across the binary — which is most of them in a small test. `TestSameNameInDifferentModulesAreDistinct` is what pins it: two modules exporting `malloc` must get two ids and leave `Len() == 2`. The narrower key returns id 0 for both, and the second symbol is never stored, so the profile attributes its samples to `libc.so`.

`TestOffsetDoesNotSplitASymbol` guards the opposite over-correction, and `TestResolveHitDoesNotAllocate` keeps the fix from being a `module + ":" + name` concatenation on the hot path.

## Pitfalls

- Keying on the raw address without the module, which collides across modules loaded at overlapping offsets and splits after relocation.
- Building the key by joining strings, which allocates once per resolved frame — millions of times during a capture.
- Using a hash of the identity as the key with no equality check, which trades a frequent collision for a rare, silent one.
