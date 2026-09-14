# Depth the Caller Chooses

## The bug

`Walk` recurses once per level:

```go
visit(root)
d, isDir := root.(*Dir)
if !isDir {
	return
}
for _, c := range d.Children {
	Walk(c, visit)          // one stack frame per level of the tree
}
```

The traversal is correct. Its *cost model* is the problem: stack usage is
proportional to depth, and depth comes from the data. A hierarchy deep enough
exhausts the goroutine stack, and the runtime's response to that is
`fatal error: stack overflow` — an unrecoverable process-wide abort.

## Why it looks correct

This is the canonical composite walk. It is what the pattern's own description
suggests, it is four lines, and it is right for every tree anybody draws on a
whiteboard.

Go's growable stacks then hide the ceiling: they start at a few kilobytes and grow
by copying, so recursion depths of tens of thousands work fine and nothing in
development ever hits the limit. The failure mode is not "slow at depth 10 000,
slower at 20 000" — it is "fine, fine, fine, process gone".

And the crash does not look like a bug in the walk. It looks like an
infrastructure incident: no stack trace anybody can act on, every in-flight
request lost, the pod restarting.

## The fix

Move the pending work to the heap:

```go
func Walk(root Node, visit Visitor) {
	if root == nil {
		return
	}

	stack := []Node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		visit(n)

		d, isDir := n.(*Dir)
		if !isDir {
			continue
		}
		for i := len(d.Children) - 1; i >= 0; i-- {
			if d.Children[i] != nil {
				stack = append(stack, d.Children[i])
			}
		}
	}
}
```

Two frames, forever, whatever the tree looks like. The pending nodes live in a
heap slice that grows the way slices do — and, unlike the goroutine stack, could
be bounded and turned into an error if you wanted a depth limit.

The reversed push is what preserves pre-order: a stack pops last-in first, so
children must go on backwards for the leftmost to come out first.

## Walkthrough

`TestStackUsageIsIndependentOfDepth` calls `runtime.Callers` from inside the
visitor and records the deepest reading. The recursive version reports frames
proportional to the tree's depth — capped only by the test's buffer — while the
iterative one reports the same handful of frames at depth 10 and depth 20 000.
That is the property; wall time and allocations would both miss it.

`TestDeepChainIsWalkedCompletely` covers the practical consequence at 100 000
levels. It is worth noticing what the buggy version does here: it may well *pass*,
because 100 000 frames still fit. Depth limits are machine- and version-dependent,
which is exactly why the stack-frame measurement is the honest assertion.

`TestDeepAndWide` and `TestVisitOrderInAWideTree` guard the conversion. Getting
the push order wrong reverses siblings — the single most common mistake when
turning recursion into a loop, and one no depth test would catch.

## Pitfalls

- Pushing children in forward order: every level's siblings come out reversed.
- Popping from the front (`stack[0]`, then reslice): that is a queue, which gives
  breadth-first order, not pre-order.
- Keeping recursion and adding a depth cap: it converts a crash into truncated
  results, and the cap is always wrong for somebody.
- `defer` inside the loop expecting per-node cleanup — defers run at function
  exit, so they now all pile up at the end instead of per level.
- Forgetting the nil-child guard when pushing, so `visit` receives a nil `Node`
  and the visitor panics.
- Trying to `recover` the overflow. Stack exhaustion is a fatal error, not a
  panic; there is nothing to recover.
- Assuming "we tested depth 50 000 and it was fine" bounds anything. The limit
  depends on frame size, architecture and Go version.
