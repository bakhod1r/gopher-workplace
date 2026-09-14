# Emptying A Container Without Replacing It

## Intuition

A slice parameter is a copy of the header; a map parameter is a copy of a pointer. Writing *through* either reaches the caller, rebinding the parameter does not. `clear` writes through: on a slice it zeroes the elements the length covers, on a map it deletes every entry.

## Approach

1. `clear(s)` to zero the elements.
2. `clear(m)` to empty the map.
3. Return the three sizes; a nil slice and a nil map are both safe arguments to `clear`.

## Solution

```go
func Reset(s []int, m map[string]int) (sLen, sCap, mLen int) {
	clear(s)
	clear(m)
	return len(s), cap(s), len(m)
}
```

## Walkthrough

`clear(s)` touches exactly `len(s)` elements — the ones the slice can see. Elements between `len` and `cap` keep whatever they held, which matters when the slice is later extended with `s[:cap(s)]`: the old values reappear. Zeroing those too means clearing `s[:cap(s)]` deliberately.

`clear(m)` is not the same as `m = make(map[string]int)`. The first keeps the allocated buckets, so refilling costs no growth — and, because Go maps never shrink, it also keeps the memory of the map's high-water mark. The second releases that memory to the collector and starts from nothing. Which you want depends on whether the map refills.

The test that reads `m["a"]` back with the comma-ok form is the one that distinguishes "emptied" from "zero values stored": after `clear`, `ok` is false.

## Pitfalls

- `s = s[:0]` inside a function to "empty" the caller's slice; the caller's header is unchanged and the data is still there.
- Zeroing a slice of pointers with `s = s[:0]` and expecting the pointees to become collectable — the array still references them; `clear` is what drops the references.
- Assuming `clear(m)` frees the map's memory; it frees the entries, not the buckets.
