# Redo, and the Branch You Threw Away

## Intuition

Think of the two stacks as one timeline with a cursor sitting between them. `done`
holds everything to the left of the cursor (applied), `undone` holds everything to
the right (applied once, then rolled back). `Undo` moves the cursor left, `Redo`
moves it right — each time transferring exactly one command between the stacks.

`Do` is the only operation that is not a cursor move: it writes a new command *at*
the cursor. Everything to the right of it described a future that no longer exists,
so it is dropped. Keep it instead and `Redo` will happily replay `set 100` onto a
counter that has since been changed by an unrelated command — silent corruption
rather than a greyed-out button.

`Set` re-capturing its previous value inside `Execute` is what makes the cycle
survivable: after undo/redo/undo it must restore the value from the *latest*
execution, not the first one.

## Approach

1. `addCmd` needs no saved state; its inverse is arithmetic.
2. `setCmd.Execute` saves `ctr.Value` into `prev`, then overwrites.
3. `Do`: return early on nil, execute, push onto `done`, set `undone = nil`.
4. `Undo`: false if `done` is empty; pop, `Undo()`, push onto `undone`.
5. `Redo`: false if `undone` is empty; pop, `Execute()`, push onto `done`.
6. `CanUndo`/`CanRedo`: length checks.

## Solution

```go
type addCmd struct {
	ctr *Counter
	n   int
}

func (c *addCmd) Execute() { c.ctr.Value += c.n }
func (c *addCmd) Undo()    { c.ctr.Value -= c.n }

func NewAdd(ctr *Counter, n int) Command { return &addCmd{ctr: ctr, n: n} }

type setCmd struct {
	ctr  *Counter
	n    int
	prev int
}

func (c *setCmd) Execute() {
	c.prev = c.ctr.Value
	c.ctr.Value = c.n
}

func (c *setCmd) Undo() { c.ctr.Value = c.prev }

func NewSet(ctr *Counter, n int) Command { return &setCmd{ctr: ctr, n: n} }

func (h *History) Do(c Command) {
	if c == nil {
		return
	}
	c.Execute()
	h.done = append(h.done, c)
	h.undone = nil
}

func (h *History) Undo() bool {
	if len(h.done) == 0 {
		return false
	}
	last := h.done[len(h.done)-1]
	h.done = h.done[:len(h.done)-1]
	last.Undo()
	h.undone = append(h.undone, last)
	return true
}

func (h *History) Redo() bool {
	if len(h.undone) == 0 {
		return false
	}
	last := h.undone[len(h.undone)-1]
	h.undone = h.undone[:len(h.undone)-1]
	last.Execute()
	h.done = append(h.done, last)
	return true
}

func (h *History) CanUndo() bool { return len(h.done) > 0 }
func (h *History) CanRedo() bool { return len(h.undone) > 0 }
```

## Walkthrough

Run `+1`, `set 100`, `+5` on a zero counter:

| stacks | value |
|---|---|
| done `[+1, set, +5]`, undone `[]` | 105 |

Three undos pop from the right of `done` and push onto `undone`, giving
done `[]`, undone `[+5, set, +1]` and a value of 0. Because `undone` was filled in
reverse, popping it also pops in reverse — `+1` first — so redo replays the original
order: 1, then 100, then 105. Two LIFO stacks facing each other give FIFO-looking
replay for free; no reversal or index arithmetic is needed.

Now the branch rule. From done `[+1, +2]`, two undos leave undone `[+2, +1]` and a
value of 0. `Do(+10)` executes, appends to `done`, and sets `undone = nil`. Had it
skipped that last line, a later `Redo` would apply `+1` to a counter now at 10 — a
value that command never ran against.

## Pitfalls

- Forgetting `h.undone = nil` in `Do`. Every other test still passes; the timeline
  quietly forks.
- Clearing the redo stack in `Undo` instead of `Do`, which makes redo impossible.
- Letting `Do(nil)` clear the redo stack, or push a nil that panics on the next undo.
- Pushing onto `undone` before calling `Undo()` on the command, or popping after —
  order matters if `Undo` panics, and reading `h.done[len(h.done)-1]` after the
  re-slice reads the wrong element.
- Appending to `undone` at the front (`append([]Command{c}, undone...)`) and then
  also popping from the back, which reverses redo order.
- Capturing `prev` in `NewSet` rather than in `Execute`: undo after a redo then
  restores a value from a state two edits ago.
- Making `CanRedo` return `len(h.done) < total` or some counter, which drifts out of
  sync with the actual stacks.
- Storing commands by value rather than as interface pointers, so `Execute`'s saved
  `prev` never reaches `Undo`.
