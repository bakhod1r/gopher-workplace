# A Lazy Pipeline

**Level:** middle  
**Topic:** 06-design-patterns-in-go — iterator

## Context

The old helpers were `func Filter([]int, func(int) bool) []int` and friends. Chaining
three of them over a million rows built three million-element slices to answer a
question the caller abandoned after the first row. Rewritten as `iter.Seq` to
`iter.Seq` stages, the same chain does work only for the values that are actually
consumed — provided every stage stays lazy and forwards the stop signal.

## Task

Implement the stub(s) in [iterfilter.go](iterfilter.go):

1. `Of` — a sequence over the given values, in order.
2. `Filter` — the values `keep` accepts, in order.
3. `Map` — `f` applied to each value, in order.
4. `First` — the first value and `true`, or `0, false` for an empty sequence,
   consuming exactly one value.

Laziness is part of the contract: building a pipeline must read nothing, `f` and
`keep` run once per value actually pulled, and when the consumer stops, every stage
stops — including the source.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Map(Filter(Of(1, 2, 3, 4), even), double)
Output: 4, 8
```

**Example 2:**

```
Input:  Map(Filter(source-of-1000, even), double); then take the First value
Output: 4 — and the source produced exactly 2 values
```

**Example 3:**

```
Input:  building Map(Filter(source, even), double) and not ranging it
Output: the source produced 0 values
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Iterator pattern** | A stage is a *transformation of traversal*, not of a collection. |
| 2 | **Seq-to-seq stages** | `func(iter.Seq[T]) iter.Seq[T]` composes by nesting closures; nothing runs until the outermost is ranged. |
| 3 | **Laziness** | The work per element happens inside `yield`, so unconsumed elements cost nothing. |
| 4 | **Stop propagation** | Returning from inside `for … range seq` reports `false` to `seq`, which is how a `break` reaches the source. |
| 5 | **Higher-order functions** | `keep` and `f` are parameters, so a stage is written once and specialised per call. |
| 6 | **Restartability** | Per-range state belongs inside the returned closure, never captured beside it. |

## Hint

Every stage has the same skeleton: `return func(yield func(int) bool) { for v := range
seq { … if !yield(x) { return } } }`. The `return` is what stops the stage above.

## Validate

```bash
make verify
```
