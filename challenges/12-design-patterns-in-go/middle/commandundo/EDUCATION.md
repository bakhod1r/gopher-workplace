# The Undo Stack

## Intuition

Undo is only simple when each command knows how to reverse itself. The history then
degenerates into a stack: push on `Do`, pop on `Undo`. LIFO is not a preference, it
is a requirement — commands compose by being applied to the result of the previous
one, so reversing them in any other order feeds each `Undo` a state it was never
promised.

The second idea is *when* the "before" state is captured. `NewUpper` is built at one
moment and executed at another; the text it must restore is whatever was there when
`Execute` ran. Recording it in the constructor bakes in a stale snapshot.

`NewAppend` shows the cheaper form of the same idea: it does not need the old text
at all, only the length it added, because trimming that many bytes off the end is a
sound inverse of appending them.

## Approach

1. Give each command a mutable field for its undo information and a `*Editor`.
2. `append.Execute` concatenates; `Undo` trims `len(s)` bytes off the end.
3. `upper.Execute` saves `ed.Text` into `prev`, then writes the upper-cased text;
   `Undo` writes `prev` back.
4. `Do` skips nil, calls `Execute`, appends to `h.done`.
5. `Undo` returns false on an empty stack; otherwise pops the last element,
   shrinks the slice, and calls `Undo` on the popped command.
6. `UndoAll` loops on `Undo` and counts.

## Solution

```go
import "strings"

type appendCmd struct {
	ed *Editor
	s  string
}

func (c *appendCmd) Execute() { c.ed.Text += c.s }
func (c *appendCmd) Undo()    { c.ed.Text = c.ed.Text[:len(c.ed.Text)-len(c.s)] }

func NewAppend(ed *Editor, s string) Command { return &appendCmd{ed: ed, s: s} }

type upperCmd struct {
	ed   *Editor
	prev string
}

func (c *upperCmd) Execute() {
	c.prev = c.ed.Text
	c.ed.Text = strings.ToUpper(c.ed.Text)
}

func (c *upperCmd) Undo() { c.ed.Text = c.prev }

func NewUpper(ed *Editor) Command { return &upperCmd{ed: ed} }

func (h *History) Do(c Command) {
	if c == nil {
		return
	}
	c.Execute()
	h.done = append(h.done, c)
}

func (h *History) Undo() bool {
	if len(h.done) == 0 {
		return false
	}
	last := h.done[len(h.done)-1]
	h.done = h.done[:len(h.done)-1]
	last.Undo()
	return true
}

func (h *History) UndoAll() int {
	n := 0
	for h.Undo() {
		n++
	}
	return n
}

func (h *History) Len() int { return len(h.done) }
```

## Walkthrough

Take `Do(append "a")`, `Do(upper)`, `Do(append "-2")` on `"base"`:

| step | text | stack |
|---|---|---|
| append "-1" | `base-1` | `[app]` |
| upper (prev = `base-1`) | `BASE-1` | `[app, upp]` |
| append "-2" | `BASE-1-2` | `[app, upp, app2]` |

`UndoAll` pops `app2` first and trims two bytes → `BASE-1`. Then `upp`, which writes
back its saved `base-1` — note that this restores the lowercase text *including* the
`-1` that was appended before it, which is only correct because the append after it
was already reversed. Then `app` trims two bytes → `base`. Reverse order is what
makes each command's saved state accurate at the moment it is used.

`Undo` pops **before** calling `last.Undo()`, so the stack is consistent even if the
undo panics, and a command can never be reversed twice off one execution.

## Pitfalls

- Undoing in insertion order: `upper` would restore `base-1` while `-2` is still
  appended, and the document ends up as garbage.
- Capturing `prev` in `NewUpper` instead of in `Execute`, so a command built early
  restores a state the document left long ago.
- Peeking without popping (`h.done[len-1]` and no re-slice), letting `Undo` reverse
  the same command forever.
- `Undo` on an empty stack indexing `h.done[-1]` instead of returning false.
- Implementing `appendCmd.Undo` as `strings.TrimSuffix(text, c.s)`: appending `""`
  or a suffix that already existed then trims the wrong bytes — the *length* is the
  correct inverse, not the content.
- Value receivers on the command methods, so `Execute` writes `prev` into a copy and
  `Undo` restores the zero string.
- `UndoAll` ranging over `h.done` while `Undo` re-slices it underneath.
- Clearing the whole stack in `UndoAll` before undoing, losing the commands.
