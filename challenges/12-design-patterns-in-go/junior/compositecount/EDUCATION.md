# Counting Leaves and Branches

## Intuition

Composite hides the difference between a leaf and a container from the *client*.
It does not abolish the difference — code that reports on the shape of the tree
still has to see it. The discipline is to keep the branching in one place: the
walk stays uniform, a single type switch decides what the node contributes, and
the recursion carries on the same way for every child.

`Count` is the version that matters at scale: two separate walks visit every node
twice, while one walk that returns a pair visits each node once and adds both
totals as it unwinds.

## Approach

1. Return `0` when the node is `nil` — nothing to count.
2. Type-switch on the node.
3. `File` is the base case: one file, no directories.
4. `*Dir` counts itself as a directory, then recurses into every child and adds
   what comes back.
5. `Count` does the same thing but accumulates both numbers in one pass.

## Solution

```go
func CountFiles(n Node) int {
	files, _ := Count(n)
	return files
}

func CountDirs(n Node) int {
	_, dirs := Count(n)
	return dirs
}

func Count(n Node) (files, dirs int) {
	switch t := n.(type) {
	case nil:
		return 0, 0
	case *Dir:
		dirs = 1
		for _, c := range t.Children {
			f, d := Count(c)
			files += f
			dirs += d
		}
		return files, dirs
	default:
		return 1, 0
	}
}
```

## Walkthrough

Take `NewDir("root", File{"top"}, NewDir("sub", File{"a"}), NewDir("empty"))`.

`Count(root)` matches `*Dir`, so `dirs` starts at `1`. The first child is a
`File`: the `default` case returns `(1, 0)`, giving `files = 1`. The second child
is `sub`, which recurses: it counts itself (`dirs = 1`), its one file
(`files = 1`), and returns `(1, 1)` — so root is now at `files = 2, dirs = 2`.
`empty` returns `(0, 1)`, and root finishes at `(2, 3)`.

Note where the `nil` check lives: `case nil` in the type switch, not
`if n == nil` before it — both work here, and the switch keeps every "what is
this node" decision in one construct.

## Pitfalls

- Writing `case Dir:` instead of `case *Dir:` — `Dir` has a pointer-receiver
  `Name`, so the interface only ever holds a `*Dir` and the value case is dead.
- Forgetting that a directory counts itself, so `CountDirs(NewDir("d"))` returns
  `0` instead of `1`.
- Implementing `Count` as `return CountFiles(n), CountDirs(n)` — correct, but it
  walks the whole tree twice, which is exactly what the single-pass contract rules
  out.
- Dropping the `nil` case: `n.(type)` handles it, but a bare `n.(*Dir)` followed
  by field access panics on a nil interface.
- Counting a nil `*Dir` stored inside an interface as a file, because `n != nil`
  is true for a typed nil pointer — build trees with `NewDir`, and treat unknown
  leaves through the `default` case.
- Accumulating into package-level variables instead of return values, which makes
  the counters unusable from two goroutines and wrong on the second call.
