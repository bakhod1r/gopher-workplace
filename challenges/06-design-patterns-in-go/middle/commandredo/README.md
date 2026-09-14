# Redo, and the Branch You Threw Away

**Level:** middle  
**Topic:** 12-design-patterns-in-go — command

## Context

Undo shipped; redo did not, and users kept hitting Ctrl-Shift-Z. The missing half is
a second stack — but the interesting rule is not "pop from the other stack", it is
what happens when someone undoes three steps and then *types something new*. The
undone branch is now unreachable: an editor greys out the redo arrow, and replaying
those commands later would apply them to a document they never saw.

## Task

Implement the stub(s) in [commandredo.go](commandredo.go):

1. `NewAdd(ctr, n)` — adds `n`, subtracts it on undo.
2. `NewSet(ctr, n)` — overwrites with `n`, and on undo restores the value held
   immediately before **that** `Execute`, not before construction.
3. `History.Do` executes, pushes onto the undo stack, and **discards the redo
   stack**. A nil command is ignored entirely — not executed, not pushed, and it
   does not clear the redo stack.
4. `History.Undo` reverses the newest done command and moves it to the redo stack.
5. `History.Redo` re-executes the most recently undone command and moves it back.
6. `History.CanUndo` / `CanRedo` report whether those calls would do anything.

Repeated undo/redo cycles over the same command must keep working.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
h.Do(NewAdd(ctr, 5))   => 5
h.Undo()               => true, 0
h.Redo()               => true, 5
h.Redo()               => false
```

**Example 2:**

```
h.Do(+1); h.Do(+2); h.Undo(); h.Undo()   // CanRedo() == true
h.Do(+10)
h.CanRedo() => false      // the new command discarded the undone branch
h.Redo()    => false      // the +1 and +2 never re-run
```

**Example 3:**

```
h.Do(+1); h.Do(set 100); h.Do(+5)   => 105
undo, undo, undo                    => 0
redo => 1, redo => 100, redo => 105   // replayed in the original order
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Command pattern** | Because a request is an object, "redo" is just executing the same object again. |
| 2 | **Two-stack timeline** | Undo pops from `done` and pushes to `undone`; redo does the reverse, so the two stacks are one timeline split at the cursor. |
| 3 | **Branch invalidation** | A new command after an undo makes the undone commands unreachable; keeping them would replay edits against a state they never applied to. |
| 4 | **LIFO on slices** | Pop with `s[len(s)-1]` plus a re-slice; the mirror ordering of the two stacks is what makes redo replay in original order. |
| 5 | **Capture at execute time** | `Set` re-captures its previous value on every `Execute`, which is what lets it be redone and undone repeatedly. |
| 6 | **Guard clauses** | Empty-stack checks and the nil-command case decide the boolean return, and must not have side effects. |

## Hint

Two stacks facing each other. The only asymmetry is in `Do` — one line that most
implementations forget.

## Validate

```bash
make verify
```
