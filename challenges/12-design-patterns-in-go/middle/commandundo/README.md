# The Undo Stack

**Level:** middle  
**Topic:** 12-design-patterns-in-go — command

## Context

The editor's Ctrl-Z was a special case per feature: a saved copy of the text for
"uppercase", a length counter for "append", a flag for everything else. Making a
command reversible instead moves that knowledge into the command itself — each one
records what it needs to reverse *itself* — and leaves the history as a plain stack
that knows nothing about editing.

## Task

Implement the stub(s) in [commandundo.go](commandundo.go):

1. `NewAppend(ed, s)` — `Execute` appends `s`; `Undo` removes exactly what it
   appended.
2. `NewUpper(ed)` — `Execute` upper-cases the whole text (ASCII only); `Undo`
   restores the text as it was **at the moment `Execute` ran**, not at construction.
3. `History.Do` executes a command and pushes it; a nil command is ignored.
4. `History.Undo` reverses the newest not-yet-undone command and reports whether it
   did anything; it pops, so nothing is undone twice.
5. `History.UndoAll` reverses everything, newest first, and returns the count.
6. `History.Len` reports how many commands can still be undone.

A command value must stay replayable: `Do`, `Undo`, `Do` on the same command works.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ed := &Editor{Text: "ab"}; c := NewAppend(ed, "cd")
c.Execute()  =>  "abcd"
c.Undo()     =>  "ab"
```

**Example 2:**

```
h.Do(NewAppend(ed, "a")); h.Do(NewAppend(ed, "bb")); h.Do(NewAppend(ed, "c"))
Text: "abbc"
h.Undo() => true, "abb"      // newest first
h.Undo() => true, "a"
h.Undo() => true, ""
h.Undo() => false            // nothing left
```

**Example 3:**

```
c := NewUpper(ed)     // built while Text == "start"
ed.Text = "middle"
c.Execute()           => "MIDDLE"
c.Undo()              => "middle"   // the state as of Execute, not construction
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Command pattern** | Making a request an object is what lets it carry its own inverse. |
| 2 | **Reversible commands** | Each command records the minimum it needs to undo — a length, or the previous text. |
| 3 | **Capture at execute time** | Construction and execution are separate events; the "before" state is only known at the second one. |
| 4 | **LIFO stacks on slices** | `append` to push, re-slice to pop; popping is what stops a command being undone twice. |
| 5 | **Interfaces and closures** | The history stores `Command`, so it never learns what an append or an uppercase is. |
| 6 | **Idempotence and replay** | `Undo` runs once per `Execute`; a command must survive being executed again afterwards. |

## Hint

`NewUpper` cannot know what to restore when it is built. Something has to be saved
inside `Execute`.

## Validate

```bash
make verify
```
