# The Composite Key That Allocates Per Lookup

## Intuition

`fmt.Sprintf("%s|%d", region, shard)` is a small interpreter. It boxes both arguments into an `[]any`, walks the format string, uses reflection to decide how to render each verb, and builds the result in a buffer it has to allocate. That is two heap allocations for what is, semantically, "join these two strings with a pipe".

Writing the same key as a concatenation removes the boxing and the buffer. It also unlocks a compiler optimisation: when a concatenated string is used only as a map index, the runtime can hash the pieces without ever materialising the joined string, so the lookup allocates nothing at all.

## Approach

1. Turn the shard into text with `strconv.Itoa`, which is already imported.
2. Join it to the region with the `|` separator using `+`.
3. Leave the format itself untouched — the key's text must not change.

## Solution

```go
return region + "|" + strconv.Itoa(shard)
```

## Walkthrough

`TestLookupIsAllocationFree` warms the table and then measures a single `Lookup("eu-west", 3)`. With `Sprintf`, `AllocsPerRun` reports exactly 2 — the argument slice and the result buffer. With the concatenation, it reports 0: `Itoa` returns one of the runtime's preallocated small-integer strings for 3, and the concatenation feeding `t.m[...]` is optimised into an allocation-free map probe. `TestKeyFormat` and `TestScaleKeepsKeySemantics` pin the text down, so a "cheaper" key that changed the separator or dropped the region would be caught: 100000 entries must still produce 100000 distinct keys.

## Pitfalls

- `fmt.Sprint(region, "|", shard)` : still reflection, still boxing, and it inserts spaces between operands of differing types.
- Caching the formatted key in a field on `Table`: it is not a property of the table, and it breaks the moment two goroutines look up different shards.
- Switching the map to `map[string]map[int]int` to avoid the string entirely: that is a signature change and a second hash, and it does not fit inside the markers.
