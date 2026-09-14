# Undo All, In The Wrong Direction

**Level:** senior  
**Topic:** 12-design-patterns-in-go — command

## Context

The editor's "revert everything" button was added on top of a working undo stack.
Single Ctrl-Z has always been correct, and so is `UndoAll` for a run of plain
appends — which is exactly why the bug survived review. The moment a document mixes
commands that save state (`upper`) with commands that trim by length (`append`,
`wrap`), "revert everything" leaves a document nobody typed: leftover brackets,
resurrected lowercase, characters shaved off the front.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[commandundoorderbug.go](commandundoorderbug.go). Find it and fix it.

`UndoAll` must:

- reverse every remembered command **newest first**, exactly as repeated `Undo`
  would;
- return how many it reversed;
- leave the history empty, so a second call reverses nothing and returns 0.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
h.Do(a); h.Do(b); h.Do(c)
h.UndoAll()

Want: undo c, undo b, undo a
Got:  undo a, undo b, undo c
```

**Example 2:**

```
ed.Text == "base"
h.Do(NewAppend(ed, "-1"))     => "base-1"
h.Do(NewWrap(ed, "[", "]!"))  => "[base-1]!"
h.Do(NewUpper(ed))            => "[BASE-1]!"
h.UndoAll()

Want: "base"
Got:  "[base-1]!"      // upper restored a snapshot that was no longer current
```

**Example 3:**

```
h.Do(NewAppend(ed, "x"))
h.UndoAll() => 1
h.UndoAll() => 0      // already correct: the history is emptied
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Command pattern** | Each command carries its own inverse, and that inverse has a precondition. |
| 2 | **Undo preconditions** | `Undo` is only valid on the state its own `Execute` produced — later edits must be peeled off first. |
| 3 | **LIFO vs FIFO** | A stack is not a queue; ranging over `h.done` walks it oldest-first, which is the wrong direction. |
| 4 | **Composed edits** | Trim-by-length and restore-a-snapshot inverses fail differently, so the wrong order can corrupt rather than panic. |
| 5 | **Reusing a primitive** | `UndoAll` is `Undo` in a loop; re-deriving it invites the two to disagree. |
| 6 | **Symmetry as a test** | "UndoAll equals repeated Undo" is the invariant that pins the behaviour down. |

## Hint

Appends alone hide the bug because they commute in aggregate. Ask what `upper.Undo`
is restoring when the edits made *after* it are still in the document.

## Validate

```bash
make verify
```
