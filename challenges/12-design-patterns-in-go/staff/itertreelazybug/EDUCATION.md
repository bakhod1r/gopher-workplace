# The Iterator That Walks the Whole Tree First

## Intuition

An `iter.Seq[V]` is a *pull* contract wearing a push costume. The consumer's loop
body becomes `yield`, and every call to `yield` is the consumer saying "I am ready
for one more". A producer that builds its entire answer before the first `yield`
has kept the shape of an iterator and thrown away the only thing an iterator is
for.

The tell here is that nothing is wrong. Order is right, `break` is honoured, the
sequence restarts. The defect is a *cost* — visible only when you measure how much
work happens before key #1 arrives. On a tree that is one node deep in practice
(the answer is the leftmost key) the buggy version does 4000 node visits and 5122
allocations; the lazy version does 11 and 0.

## Approach

1. Recurse instead of collect: a `walk(n *Node) bool` closure over `yield`.
2. In-order is `left, self, right` — and the natural Go spelling of "do each in
   turn, stopping at the first refusal" is `&&`, which short-circuits.
3. `walk` returns `false` once the consumer has stopped, so every ancestor frame
   unwinds without another `yield` and without touching its right subtree.
4. Declare the closure in two steps (`var walk func(*Node) bool` then `walk = …`)
   so it can call itself.

## Solution

```go
func (t *Tree) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		var walk func(n *Node) bool
		walk = func(n *Node) bool {
			if n == nil {
				return true
			}
			t.visits++
			return walk(n.Left) && yield(n.Key) && walk(n.Right)
		}
		walk(t.root)
	}
}
```

The `inorder` helper is now unused; unused functions and methods are legal Go, so
the puzzle compiles either way. Delete it.

## Walkthrough

Take `FirstAbove(-1)` on a balanced 4000-node tree. The consumer wants the
smallest key, and it stops on the first one it is given.

Fixed: `walk(root)` calls `walk(root.Left)` before doing anything else, and that
recursion descends the left spine — about 11 frames for 4000 balanced nodes. The
leftmost node has no left child, so `walk(nil)` returns `true`, `yield(k)` runs,
the consumer's `return` makes it report `false`, and the `&&` collapses: no right
subtree is touched, and every ancestor returns `false` in turn. 11 visits, 0
allocations — the closure and the frames all stay on the stack.

Buggy: `t.inorder(t.root)` runs first. It visits all 4000 nodes and builds slices
on the way back up — `append(t.inorder(n.Left), n.Key)` allocates or grows at
nearly every node, and `append(keys, t.inorder(n.Right)...)` copies the right
subtree's whole slice into it. That is the 5122 allocations. Only then does the
loop start, and `yield` is called exactly once before the consumer stops. All the
work was done for a consumer that wanted one number.

`TestAllAllocatesIndependentlyOfTreeSize` is the dial. It measures at 1000 and
4000 nodes and asserts both an absolute ceiling of 8 and that the larger tree
costs no more than the smaller plus 2. The buggy version reports 1282 and 5122 —
a clean 4× — so no constant-factor tweak (a `make([]int, 0, n)` preallocation,
say) reaches the ceiling. Only becoming lazy does.

## Pitfalls

- Materialising the traversal and then ranging the slice — the bug: it looks lazy
  because the outer function is a closure, and it is not.
- "Fixing" it by preallocating with `make([]int, 0, t.Size())`: one allocation
  instead of thousands, still every node visited before the first yield, still
  linear in the tree. The two-size dial catches it.
- Writing `walk(n.Left); yield(n.Key); walk(n.Right)` and dropping the `bool` — a
  `yield` after the consumer stopped is a runtime panic, not a no-op.
- Returning `true` from `walk` unconditionally, so the stop never reaches the
  ancestors and the right subtrees are still walked.
- Getting the `&&` order wrong: `yield(n.Key) && walk(n.Left) && walk(n.Right)` is
  pre-order, and the keys come out unsorted.
- Forgetting the two-step declaration — `walk := func(...)` cannot reference
  `walk` inside its own body.
- Hoisting the closure out of the returned function to "save an allocation": it
  captures `yield`, which is per-range, so the sequence stops being restartable.
- Assuming an explicit stack is required. It is a fine alternative, but it
  allocates a slice that grows with depth; the recursive walk allocates nothing at
  all here.
