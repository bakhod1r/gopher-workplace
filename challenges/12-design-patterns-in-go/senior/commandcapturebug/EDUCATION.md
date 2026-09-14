# The Snapshot Taken Too Early

## Intuition

The whole point of the command pattern is that a request stops being an instant and
becomes a value: built here, run there, possibly much later. Every property a command
records has to be pinned to the right one of those two moments.

- The **arguments** belong to construction. `s` is what the user asked for when they
  recorded the macro.
- The **undo information** belongs to execution. It describes the document the
  command actually displaced, and nobody knows what that is until `Execute` runs.

`prev := *ed` in the constructor confuses the two. It reads the receiver, copies the
struct, and hands both closures a frozen snapshot of a document that will have moved
on by the time anyone reverses anything.

The subtlety is that `ed` itself is fine. The pointer is captured by the closures and
stays live; it is `*ed` — the dereference — that collapses a live reference into a
dead copy at the instant the constructor runs.

## Approach

1. Declare `prev` in the constructor but leave it **unassigned**, so both closures
   capture the same variable rather than a value.
2. Assign it inside `exec`, immediately before overwriting the document.
3. `undo` writes `prev` back through the pointer.

Because `prev` is written on every `Execute`, the command is automatically
replayable: the second run records the second "before" state and forgets the first.

## Solution

```go
func NewReplace(ed *Editor, s string) Command {
	var prev Editor
	return cmdFunc{
		exec: func() {
			prev = *ed
			ed.Text = s
		},
		undo: func() { *ed = prev },
	}
}
```

Saving just the field (`var prev string` / `prev = ed.Text` / `ed.Text = prev`) is
equally correct here and cheaper. Copying the whole struct is the more honest shape
for a receiver that later grows a second field — as long as the copy is taken at the
right time.

## Walkthrough

The macro test is the one that pins it. Three commands are **built** first, against a
document reading `"a"`:

| built | snapshot taken by the buggy constructor |
|---|---|
| append `b` | (none — appends undo by length) |
| append `c` | (none) |
| replace `Z` | `Editor{Text: "a"}` ← the bug |

Then they **run**: `"a"` → `"ab"` → `"abc"` → `"Z"`. Undoing the replace should put
back `"abc"`, the document it displaced. The buggy version writes `"a"`, the document
as of construction, and the two appends are erased without ever being undone — the
history still believes they are pending, so `UndoAll` then trims their bytes off a
string that no longer contains them (`"base"` in the four-command test comes back as
`"ba"`).

Note how badly a plain unit test hides this. `c := NewReplace(ed, "new"); c.Execute();
c.Undo()` passes with the bug, because nothing happened between the two moments the
code conflates. Only a gap — a macro, a queue, a scheduler — separates them.

`TestReplaceIsReplayable` closes the other half: with the snapshot in the
constructor, `prev` is written once and every later undo restores that same original
text forever.

## Pitfalls

- `prev := *ed` (or `prev := ed.Text`) in the constructor: the classic capture-too-
  early. It reads correctly and passes every back-to-back test.
- Assuming the closure's captured `ed` saves you — it does, for *writing*; the copy
  was already taken.
- Storing `prev` in a value-receiver command struct so `Execute` writes it to a copy
  and `Undo` restores the zero value.
- Assigning `prev` inside `undo` instead of `exec` — it then records the state it is
  about to overwrite, which is the state the command itself created.
- Making `prev` a package-level or shared variable, so two replace commands in the
  same macro trample each other's snapshot.
- Reversing by re-deriving the old text (`strings.TrimSuffix`, recomputing) instead
  of recording it: a replace destroys information, so it must be saved, not deduced.
- Reading the document in the constructor "just to validate" — any read at build time
  is a state that can go stale before `Execute`.
