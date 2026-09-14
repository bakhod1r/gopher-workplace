# A Map in Key Order

**Level:** junior  
**Topic:** 12-design-patterns-in-go — iterator

## Context

A quota table lives in a `map[string]int`. The report it feeds came out in a
different order on every run, because Go randomises map iteration on purpose. The
report should not have to sort anything itself — the table should hand out an
iterator that is *already* in key order.

## Task

Implement the stub(s) in [itermap.go](itermap.go):

1. `SortedKeys` — an `iter.Seq[string]` over the map's keys, ascending.
2. `Sorted` — an `iter.Seq2[string, int]` over key/value pairs, ordered by key.
   Each value must be the one belonging to its own key.
3. `Total` — sums the values of an `iter.Seq2[string, int]`.

A nil map yields nothing, and ranging the same sequence twice must yield the same
pairs both times.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  for k := range SortedKeys(map[string]int{"pear": 1, "apple": 2})
Output: "apple", "pear"
```

**Example 2:**

```
Input:  for k, v := range Sorted(map[string]int{"b": 20, "a": 10})
Output: ("a", 10), ("b", 20)
```

**Example 3:**

```
Input:  Total(Sorted(map[string]int{"a": 2, "b": 3, "c": 5}))
Output: 10
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Iterator pattern** | Traversal order is a property of the iterator, not of the collection it walks. |
| 2 | **Randomised map order** | Ranging a map directly gives no order guarantee, so an ordered iterator must sort. |
| 3 | **`iter.Seq2`** | A two-value sequence: `func(yield func(K, V) bool)`, which `range` unpacks into `k, v`. |
| 4 | **`slices` and `maps`** | `slices.Sorted(maps.Keys(m))` collects the keys and orders them in one step. |
| 5 | **Where the work happens** | Sorting inside the returned closure keeps the constructor cheap and each `range` self-contained. |
| 6 | **Lookup while yielding** | Yield `m[k]`, not a value captured from a parallel slice, so pairs cannot drift apart. |

## Hint

`maps.Keys` is itself an `iter.Seq`; `slices.Sorted` turns one into an ordered slice.

## Validate

```bash
make verify
```
