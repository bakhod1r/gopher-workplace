# A Map in Key Order

## Intuition

A map has no order, so an ordered iterator has to manufacture one: collect the keys,
sort them, then walk the sorted keys and look each value back up. The sort belongs
*inside* the returned closure, so every `range` gets a fresh, correctly ordered pass
and the sequence stays restartable.

## Approach

1. `slices.Sorted(maps.Keys(m))` gives the keys in ascending order.
2. Loop over that slice, calling `yield` for each key (and `m[k]` for `Sorted`).
3. Return as soon as `yield` reports `false`.
4. `Total` just ranges and adds the values.

## Solution

```go
func SortedKeys(m map[string]int) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, k := range slices.Sorted(maps.Keys(m)) {
			if !yield(k) {
				return
			}
		}
	}
}

func Sorted(m map[string]int) iter.Seq2[string, int] {
	return func(yield func(string, int) bool) {
		for _, k := range slices.Sorted(maps.Keys(m)) {
			if !yield(k, m[k]) {
				return
			}
		}
	}
}

func Total(seq iter.Seq2[string, int]) int {
	sum := 0
	for _, v := range seq {
		sum += v
	}
	return sum
}
```

The imports become `iter`, `maps`, and `slices`.

## Walkthrough

`Sorted(map[string]int{"b": 20, "a": 10})` returns a closure; nothing has been sorted
yet. The `range` calls it, the closure builds `["a" "b"]`, yields `("a", m["a"])` =
`("a", 10)`, then `("b", 20)`. Because the value is looked up from the key being
yielded, the pair can never come apart — even if a later refactor changes the sort.

A nil map gives `maps.Keys` nothing to yield, `slices.Sorted` returns an empty slice,
the loop body never runs, and the sequence ends immediately.

## Pitfalls

- Ranging the map directly: the tests run the same sequence twenty times precisely
  because a single run can come out sorted by luck.
- Sorting once outside the closure and reusing that slice: correct today, but the
  order then reflects the map as it was when `Sorted` was *called*, not when it was
  ranged.
- Collecting keys and values into two parallel slices and sorting only the keys —
  the pairs silently desynchronise.
- Ignoring `yield`'s `false` result, which panics as soon as a caller `break`s.
- Using `for k, v := range seq` on an `iter.Seq2` but summing `k`; the first variable
  is the key.
- Assuming `maps.Keys` returns a slice — in modern Go it returns an `iter.Seq`, which
  is why `slices.Sorted` (not `slices.Sort`) is the collector.
