# Undo All, In The Wrong Direction

## Intuition

An undoable command is a pair of functions with a contract between them: `Undo` may
only run on the document state that its own `Execute` produced. `upperCmd` restores a
saved string; that string is only the right answer while nothing has been layered on
top of it. `appendCmd` shaves `len(s)` bytes off the end; those are only *its* bytes
while nothing else has been appended since.

So the stack is not an implementation detail — it is the mechanism that keeps every
command's precondition true when its turn comes. Reversing newest first peels the
edits back one layer at a time, and each command finds the document exactly as it
left it.

The buggy `UndoAll` ranges over `h.done`, which walks it **oldest first**. It is a
convincing loop, and for a document edited only by appends it even produces the right
final text: the total number of bytes trimmed is the same whichever order you trim
them in. Mix in a command whose inverse is a snapshot and the illusion collapses.

## Approach

1. Notice that `Undo` already does the whole job: bounds check, pop, reverse.
2. `UndoAll` should therefore *drive* `Undo` rather than re-implement the walk.
3. Loop while `Undo` reports it reversed something, counting.
4. The stack empties itself, so no explicit re-slice is needed and nothing can be
   reversed twice.

## Solution

```go
func (h *History) UndoAll() int {
	n := 0
	for h.Undo() {
		n++
	}
	return n
}
```

Writing the walk out by hand is also fine, as long as it goes backwards and pops:

```go
func (h *History) UndoAll() int {
	n := 0
	for i := len(h.done) - 1; i >= 0; i-- {
		h.done[i].Undo()
		n++
	}
	h.done = h.done[:0]
	return n
}
```

The one-liner is preferable: there is then exactly one place in the package that
knows what "reverse the newest command" means.

## Walkthrough

Start from `"base"` and apply append `-1`, wrap `[`/`]!`, upper:

| step | text | snapshot saved |
|---|---|---|
| append `-1` | `base-1` | — |
| wrap | `[base-1]!` | — |
| upper | `[BASE-1]!` | `prev = "[base-1]!"` |

Correct, newest first: `upper.Undo` writes back `[base-1]!` — accurate, because the
document is byte-for-byte what `upper.Execute` was handed. `wrap.Undo` slices off
`[` and `]!` → `base-1`. `append.Undo` trims two bytes → `base`.

Buggy, oldest first: `append.Undo` trims the final two bytes of `[BASE-1]!` — which
are `]!`, not `-1` — leaving `[BASE-1`. `wrap.Undo` then slices `[1:5]` → `BASE`.
Finally `upper.Undo` writes back its stale snapshot `[base-1]!`, and that is the
document the user is left with: the *starting* text of the last command instead of
the starting text of the first.

Note that no step panicked and no error was returned. The document was silently
rewritten, which is why the regression test asserts the undo *order* directly with a
recording command rather than only checking the final string.

## Pitfalls

- Ranging over `h.done` — `for _, c := range h.done` is oldest-first, and reads as
  natural Go right up until you ask what order it needs to be.
- Testing `UndoAll` only with appends: their lengths sum the same either way, so the
  final text is correct and the bug is invisible.
- Reversing the slice in place first (`slices.Reverse(h.done)`) and then ranging: it
  works, but it mutates the history, so a panic mid-undo leaves the stack scrambled.
- Clearing `h.done` **before** the loop, which drops the commands you were about to
  reverse (or, with `h.done = nil`, undoes nothing at all).
- Re-implementing the pop inside `UndoAll` and letting it drift from `Undo` — the
  `UndoAll == repeated Undo` invariant is exactly what the test pins.
- Calling `Undo` on commands without popping them, so a second `UndoAll` reverses
  everything a second time and shreds the document.
- Iterating with a cached `len(h.done)` while the loop body re-slices the same
  field underneath it.
