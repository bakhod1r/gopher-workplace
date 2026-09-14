# The Walk That Never Ended

## The bug

`Walk` recurses with no memory of where it has been:

```go
visit = func(n Node) {
	out = append(out, n)
	d, isDir := n.(*Dir)
	if !isDir {
		return
	}
	for _, c := range d.Children {
		visit(c)
	}
}
```

Every child is followed unconditionally. A directory that contains itself sends
`visit` straight back into itself; a two-node loop alternates forever. There is no
base case, because the base case was "leaves exist and the structure is finite" —
true of a tree, not of a graph.

The same omission produces a quieter wrong answer without any cycle: a directory
linked in from two places is reported twice, and `Size` counts its files twice.

## Why it looks correct

For a tree it *is* correct: pre-order, children in order, leaves terminate the
recursion. It matches every diagram of the composite pattern, and it is the code
in every tutorial.

The assumption it rests on is never written down anywhere and never enforced.
`Children` is a `[]Node` of plain pointers; `Add` takes any node. Nothing rejects
`d.Add(d)`. The structure was a tree only because the code that built it happened
to build trees — and that changed in a feature that had nothing to do with
traversal.

The failure is also unusually violent. Unbounded recursion in Go grows the
goroutine stack until it hits the limit and then raises `fatal error: stack
overflow`, which **cannot** be recovered: no `recover`, no per-request isolation,
the process dies.

## The fix

Keep an identity-keyed visited set:

```go
func Walk(root Node) []Node {
	if root == nil {
		return nil
	}

	var out []Node
	visited := make(map[Node]bool)
	var visit func(n Node)
	visit = func(n Node) {
		if n == nil || visited[n] {
			return
		}
		visited[n] = true
		out = append(out, n)

		d, isDir := n.(*Dir)
		if !isDir {
			return
		}
		for _, c := range d.Children {
			visit(c)
		}
	}
	visit(root)
	return out
}
```

`map[Node]bool` keys on the interface value, which for `*Dir` and `*File` is the
pointer — so it is genuine identity, not name equality. Two files both called
`a.txt` in different directories are different keys; the same `*Dir` reached by
two paths is one.

## Walkthrough

`TestTwoNodeCycleTerminates` builds `a → b → a`. The buggy walk emits
`a, b, a, b, …` until the stack dies. With the visited set, the second visit to
`a` returns immediately, so the walk yields `[a, b, leaf]` — the whole reachable
set, once each.

`TestSharedNodeIsVisitedOnce` is the no-cycle half, and it fails differently:
nothing hangs, `Names` simply repeats `shared` and `s`, and `Size` reports 10
instead of 5. Same missing set, same fix; only one of the two symptoms crashes.

`TestSharedNodeIsNotACycle` guards the over-correction. `HasCycle` tracks the
nodes *on the current path* and removes each one on the way back out — being
reachable twice is not a cycle, being your own ancestor is. Reusing the visited
set for that question would call a legitimate shared subtree a cycle.

## Pitfalls

- Tracking visited nodes but never clearing… or clearing them on the way out, as
  `HasCycle` does: the on-path set answers "is there a cycle?", the visited set
  answers "have I already reported this?". Using one for the other is wrong in
  both directions.
- Keying the set by `n.Name()`: two distinct files with the same name silently
  collapse into one, and half the tree disappears.
- Capping the depth ("no tree is deeper than 100"): it stops the crash and
  truncates real data, and the limit is always wrong for somebody.
- Rewriting the walk iteratively with an explicit stack and no visited set — the
  loop still never ends; it just stops being a *stack* overflow.
- Deduplicating the output afterwards (`slices.Compact` on the result), which does
  nothing for the cycle because the walk never returns to be deduplicated.
- Marking visited *after* recursing into the children, so the cycle is entered one
  more time before the mark exists.
