# Visiting a composite

## Intuition

Two dispatches happen per node. The first is dynamic: the caller holds a `Node`
and calls `Accept`, so Go picks `File.Accept` or `(*Dir).Accept`. The second is
static: inside that method the concrete type is known, so it calls `VisitFile` or
`VisitDir` directly. Together that is *double dispatch* — the reason a visitor
never needs a type switch, and the reason adding a visitor never touches the tree.

The recursion is written exactly once, in `(*Dir).Accept`. `Names` and `TotalSize`
are then not walks at all; they are accumulators handed to an existing walk.

## Approach

1. `File.Accept`: `v.VisitFile(f)` — a leaf has nothing below it.
2. `(*Dir).Accept`: `v.VisitDir(d)` first, then `child.Accept(v)` in slice order.
   Self-first is what makes it pre-order.
3. `Names`: guard nil root, declare `var out []string`, `root.Accept(FuncVisitor{...})`
   with both funcs appending their name, return `out`.
4. `TotalSize`: same shape with `var total int` and only the `File` func set —
   the nil `Dir` func is ignored, which is what `FuncVisitor` is for.

## Solution

```go
func (f File) Accept(v Visitor) { v.VisitFile(f) }

func (d *Dir) Accept(v Visitor) {
	v.VisitDir(d)
	for _, c := range d.Children {
		c.Accept(v)
	}
}

func Names(root Node) []string {
	if root == nil {
		return nil
	}
	var out []string
	root.Accept(FuncVisitor{
		File: func(f File) { out = append(out, f.FileName) },
		Dir:  func(d *Dir) { out = append(out, d.DirName) },
	})
	return out
}

func TotalSize(root Node) int {
	if root == nil {
		return 0
	}
	var total int
	root.Accept(FuncVisitor{
		File: func(f File) { total += f.Bytes },
	})
	return total
}
```

## Walkthrough

For `NewDir("root", File{"a",1}, NewDir("sub", File{"b",2}), File{"c",3})`:

`root.Accept` reports `root`, then walks its children left to right. `File{"a"}`
reports itself and returns. `sub` reports itself *before* descending, so `sub`
lands before `b`. `File{"c"}` reports last. Result: `root a sub b c`.

`TotalSize` over the same tree runs the identical traversal; only the `File` func
is set, so the two directory visits do nothing and the sum is `1+2+3`.

Nothing is consumed: `Accept` only reads `d.Children`, so a second walk yields the
same sequence — which is why `Names` is idempotent.

## Pitfalls

- Calling `v.VisitDir(d)` *after* the child loop — that is post-order, and every
  order assertion fails.
- Type-switching inside the visitor (`switch n := node.(type)`), which throws away
  the whole point of double dispatch.
- Re-implementing the recursion inside `Names`/`TotalSize` instead of reusing
  `Accept`, so a future node kind has to be handled in three places.
- Ranging `d.Children` and calling `Accept` on a copy of the loop variable's
  *interface* is fine — but taking `&c` for a `File` child and expecting mutation
  to stick is not: `File` is visited by value.
- Forgetting the nil guard in `Names`/`TotalSize` — `root.Accept` on a nil
  interface panics.
- Returning `[]string{}` instead of `nil` for a nil root; the test distinguishes them.
- Counting directories in `TotalSize` because the `Dir` func was filled in "for
  symmetry".
