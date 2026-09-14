# Ranging Over a Slice

**Level:** junior  
**Topic:** 06-design-patterns-in-go — iterator

## Context

A reporting package hands out slices of its internal data. Callers only ever loop
over them, but every hand-out copies the slice — and the ones that do not, leak the
internals. The fix is to hand out an *iterator* instead: a function callers can
`range` over, which the package controls.

Go spells that iterator as `iter.Seq[V]` — a function taking a `yield` callback.

## Task

Implement the stub(s) in [iterslice.go](iterslice.go):

1. `Values` — returns an `iter.Seq[int]` yielding every element of the slice in
   order. A nil or empty slice yields nothing.
2. `Indexed` — returns an `iter.Seq2[int, int]` yielding `(index, element)` pairs.
3. `Collect` — drains an `iter.Seq[int]` into a fresh slice, in order. Collecting
   an empty sequence returns an empty **non-nil** slice.

A sequence must be restartable: ranging over the same `iter.Seq` twice yields the
same values both times.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  for v := range Values([]int{3, 1, 2})
Output: 3, 1, 2
```

**Example 2:**

```
Input:  for i, v := range Indexed([]int{7, 8})
Output: (0, 7), (1, 8)
```

**Example 3:**

```
Input:  Collect(Values(nil))
Output: []int{}   // empty, and not nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Iterator pattern** | The collection exposes traversal, not its storage; the caller never sees the backing slice. |
| 2 | **`iter.Seq` / `iter.Seq2`** | These are plain function types — `func(yield func(V) bool)` — that `range` knows how to drive. |
| 3 | **The `yield` callback** | `range` compiles the loop body into `yield`; calling it once per element is what produces an iteration. |
| 4 | **Closures** | The returned function captures the slice, so the traversal state lives inside the call, not outside it. |
| 5 | **Restartability** | Each `range` invokes the sequence afresh, so a sequence that keeps its position outside the closure runs dry. |
| 6 | **Nil vs empty slices** | A nil slice ranges zero times; `Collect` must still return something non-nil. |

## Hint

`Values` does not loop — it *returns* the function that will.

## Validate

```bash
make verify
```
