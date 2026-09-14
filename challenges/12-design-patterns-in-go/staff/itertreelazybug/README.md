# The Iterator That Walks the Whole Tree First

**Level:** staff  
**Topic:** 12-design-patterns-in-go — iterator

## Context

An index service keeps its keys in a binary search tree and hands them out as an
`iter.Seq[int]`. Every consumer that reads the whole tree is happy. The ones that
read a prefix — "smallest key above this watermark", a paginated scan that takes
twenty keys — are the hot path, and they are the ones burning CPU: profiles show
thousands of allocations per lookup on a tree that answers on the third node.

The sequence is correct. It yields ascending keys, it honours `break`, it is
restartable. It just does all of its work before the consumer has asked for
anything.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[itertreelazybug.go](itertreelazybug.go). Find it and fix it.

Required behaviour:

- `All` yields every key in ascending order, and the sequence stays restartable;
- it visits a node only when the consumer has pulled far enough to need it, so
  `Visits` after an early `break` is proportional to the tree's *depth*, not its
  size;
- its allocation cost is flat: ranging the first key of a 4000-node tree costs
  what ranging the first key of a 1000-node tree costs;
- `yield` reporting `false` still stops it immediately.

The graded test is a dial. It measures `testing.AllocsPerRun` at two tree sizes
and fails a solution whose cost grows with the tree, so a fix that merely trims
the constant will not pass.

The unused helper left behind after your fix may stay or go; adjusting the import
list is allowed. Nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
for k := range balanced(4000).All() { break }

Want: 11 nodes visited, 0 allocations
Got:  4000 nodes visited, 5122 allocations
```

**Example 2:**

```
t.FirstAbove(-1)  on a 4000-node tree     // the answer is the leftmost key

Want: 0, true, with ~11 nodes visited
Got:  0, true, with 4000 nodes visited
```

**Example 3:**

```
for k := range t.All() { ... }   // consumed to the end
Output: every key, ascending      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Iterator pattern** | The point of a sequence is that production is driven by consumption — a producer that finishes first is a slice with extra steps. |
| 2 | **Lazy recursive traversal** | A recursive walk yields from inside the recursion: `walk(n.Left) && yield(n.Key) && walk(n.Right)`. |
| 3 | **Propagating the stop signal** | Each recursive frame must return `false` upward so every ancestor unwinds — `&&` short-circuits, which is exactly the semantics you want. |
| 4 | **Allocation as a contract** | "Lazy" is measurable. `testing.AllocsPerRun` at two input sizes separates a constant cost from a linear one. |
| 5 | **Naive slice concatenation** | `append(append(left, k), right...)` reallocates at every level: O(n) allocations and O(n log n) copying for one traversal. |
| 6 | **Reading a dial test** | A ceiling measured at two sizes cannot be passed by micro-optimising; only a change in complexity class clears it. |

## Hint

Every key is in a slice before the consumer sees the first one. Ask what has to
happen for the consumer to see key #1 — and make only that happen.

## Validate

```bash
make verify
```
