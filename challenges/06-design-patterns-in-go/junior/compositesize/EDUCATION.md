# Tree Size

## Intuition

A tree is only hard while the client has to know what it is standing on. Give the
leaf and the container the same interface and the recursion writes itself: a file
knows its own size, a directory knows how to add up whatever its children report.
Neither one needs a type switch, and neither one changes when a new kind of node
appears.

## Approach

1. `File.Size` returns the stored byte count — the base case.
2. `Add` appends to `d.Children` on a pointer receiver and returns `d`.
3. `Dir.Size` ranges over `Children`, calls `Size()` on each, and sums.
4. Nothing special is needed for an empty directory: ranging a nil slice yields
   zero iterations, so the sum stays `0`.

## Solution

```go
func (f File) Size() int { return f.Bytes }

func (d *Dir) Add(children ...Node) *Dir {
	d.Children = append(d.Children, children...)
	return d
}

func (d *Dir) Size() int {
	total := 0
	for _, c := range d.Children {
		total += c.Size()
	}
	return total
}
```

## Walkthrough

Take `NewDir("root").Add(File{"top", 10}, NewDir("sub").Add(File{"a", 5}))`.

`root.Size()` starts at `0`. The first child is a `File`, whose `Size` returns
`10`, so the total is `10`. The second child is a `*Dir`; the call is the same
`c.Size()`, dispatched dynamically to `Dir.Size`, which sums its one child to `5`
and returns. `root` adds that to get `15`. The outer loop never learned that the
second child was a directory — the interface hid it.

## Pitfalls

- Writing `Add` with a value receiver (`func (d Dir) Add(...) Dir`): the append
  lands on a copy and the caller's directory stays empty.
- Returning a new `*Dir` from `Add` instead of `d`, so chaining works but the
  original variable is left behind.
- Type-switching in `Dir.Size` (`if f, ok := c.(File); ok { … }`) — that is the
  branching the pattern exists to delete, and it breaks on the first new node type.
- Giving `Dir` a `Bytes` field and adding it in: a directory has no size of its
  own here, so that double-counts nothing but invents a number.
- Guarding with `if d.Children == nil { return 0 }` — correct, but unnecessary;
  `range` over a nil slice is already a no-op.
- Storing `Dir` (not `*Dir`) in a `[]Node`: with a pointer-receiver `Name`/`Size`,
  the value does not implement `Node` and the code will not compile.
