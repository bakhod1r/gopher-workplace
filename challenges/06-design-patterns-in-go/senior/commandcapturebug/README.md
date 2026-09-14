# The Snapshot Taken Too Early

**Level:** senior  
**Topic:** 12-design-patterns-in-go — command

## Context

Single edits undo perfectly. Macros do not. The recorder builds every command in a
macro up front and only then runs them in sequence, and when a user reverts a macro
that ends in a "replace document" step, the text that comes back is the document as
it was *before the macro started* — the intermediate edits are silently thrown away.
`NewAppend` and `NewUpper` are clean; the replace command is not.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[commandcapturebug.go](commandcapturebug.go). Find it and fix it.

`NewReplace(ed, s)` must:

- on `Execute`, set the document to `s`;
- on `Undo`, restore the document exactly as it was **when `Execute` ran** — not as
  it was when the command was built;
- stay replayable: `Execute`, `Undo`, `Execute`, `Undo` must work, each `Undo`
  restoring what the matching `Execute` found.

Constructing a command must not depend on reading the document.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ed.Text == "old"
c := NewReplace(ed, "new")
ed.Text = "later"
c.Execute()  => "new"
c.Undo()

Want: "later"
Got:  "old"      // the constructor's snapshot came back
```

**Example 2:**

```
ed.Text == "a"
Macro: append "b", append "c", replace "Z"   // all three built, then all three run
Text: "Z"
h.Undo()

Want: "abc"
Got:  "a"        // two intermediate edits vanished
```

**Example 3:**

```
ed.Text == "old"
c := NewReplace(ed, "new")
c.Execute(); c.Undo()
Output: "old"    // already correct: built and run back to back
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Command pattern** | Construction and execution are two separate events, often far apart in time. |
| 2 | **Capture time** | A closure captures a *variable*; `prev := *ed` captures a *value*, freezing it at the wrong moment. |
| 3 | **Value vs pointer** | `*ed` copies the receiver; `ed` keeps the identity that later edits are visible through. |
| 4 | **Closures over variables** | Declaring `prev` outside and assigning it inside `Execute` shares one cell between both closures. |
| 5 | **Replayability** | A command re-executed must record afresh, or the second undo restores the first execution's state. |
| 6 | **Latent bugs** | Build-then-run-immediately hides the defect; only deferred execution — macros, queues, schedulers — exposes it. |

## Hint

Compare `NewReplace` with `NewUpper` line by line. One of them reads the document
inside `Execute`; the other reads it before returning.

## Validate

```bash
make verify
```
