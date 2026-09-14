# The File That Accepted Children

## The bug

The leaf's `Add` returns success and does nothing:

```go
func (f *File) Add(child Node) error {
	return nil
}
```

The child is not stored — a `File` has nowhere to store it — but the caller is
told the operation succeeded. Every layer above believes the node is in the tree:
`Insert` returns nil, the import job counts a success, and the document exists
nowhere.

## Why it looks correct

It satisfies the interface, which is the bar a lot of stub implementations are
written to clear. It cannot panic, it cannot corrupt anything, and it keeps the
composite's promise that every node has the same methods.

There is even a plausible argument behind it — "a leaf has no children, so adding
is a no-op" — that is exactly wrong in the same way "ignoring an error is
handling it" is wrong. A no-op is a legitimate implementation when the *effect*
is genuinely unnecessary. Here the effect was requested, is impossible, and the
caller is not told.

Nothing in the type system objects. `Children()` returning nil for a leaf is
correct, so no test that looks at a leaf in isolation notices anything, and the
bug only surfaces as missing data somewhere else entirely.

## The fix

Say no:

```go
func (f *File) Add(child Node) error {
	return ErrNotAContainer
}
```

That restores the postcondition the whole tree depends on: `err == nil` from
`Add` means the child is in the tree and can be found again. `Insert` already
returns the parent's error unchanged, so the refusal travels to the caller with
no other change.

Note what the fix does *not* do: it does not check `child == nil` first. A leaf
refuses everything, so the reason it refuses is always the same one, and reporting
`ErrNilChild` from a node that could not have accepted a valid child either would
point the caller at the wrong problem.

## Walkthrough

`TestInsertedNodeIsFindableOrTheErrorSaysWhyNot` states the invariant directly:
if `Insert` returns nil, `find` must locate the node. With the bug, `Insert` under
`root/a.txt` returns nil and the node is nowhere — the test fails on the exact
sentence a caller would have written in their head.

`TestLeafRefusalIsDistinguishableFromNotFound` covers the tempting shortcut of
having `Insert` pre-check whether the parent is a `*Dir` and return `ErrNotFound`
otherwise. That collapses two different situations — the path is wrong, versus the
path is right and the target cannot hold children — into one message, and sends
whoever reads the log looking for a typo that is not there.

`TestALeafStaysALeaf` checks the other half: refusing must also mean storing
nothing. An implementation that squirrels the child away in an unexported field to
"keep it just in case" makes `Size()` and `Children()` disagree about what the
tree contains.

## Pitfalls

- `panic("cannot add to a file")`: it does surface the problem, but it converts a
  recoverable caller mistake — filing under the wrong path — into a crash.
- Returning `ErrNilChild` for every refusal, which names the wrong cause.
- Having `Insert` type-switch on `*Dir` and refuse there instead: it works today
  and breaks the moment a second container type is added, because the knowledge
  lives outside the nodes.
- Silently converting the leaf into a directory to accept the child — now the tree
  contains a node that is a file *and* has children, and `Size()` counts it twice.
- Logging the refusal and returning nil. The caller still cannot react, and a log
  line is not an error.
- Assuming the fix belongs in the interface (`Add` removed from `Node`,
  `Container` introduced). It is the better long-term design, but it changes the
  signature — and the immediate bug is that an existing error return is going
  unused.
