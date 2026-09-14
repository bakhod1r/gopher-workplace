// Package commandredo — Gopher Workplace challenge.
package commandredo

// Counter is the receiver commands act on. The zero Counter holds 0.
type Counter struct {
	Value int
}

// Command is a reversible request. Execute applies it; Undo reverses exactly one
// Execute. A command may be executed again after being undone.
type Command interface {
	Execute()
	Undo()
}

// NewAdd returns a command that adds n to the counter and subtracts it on undo.
//
// Examples:
//
//	c := NewAdd(ctr, 5)
//	c.Execute()   // Value += 5
//	c.Undo()      // Value -= 5
func NewAdd(ctr *Counter, n int) Command {
	// TODO(candidate): build a reversible add command.
	panic("not implemented")
}

// NewSet returns a command that overwrites the counter with n and, on undo,
// restores the value the counter held immediately before that Execute.
//
// Examples:
//
//	ctr := &Counter{Value: 3}
//	c := NewSet(ctr, 9)
//	c.Execute()   // Value == 9
//	c.Undo()      // Value == 3
func NewSet(ctr *Counter, n int) Command {
	// TODO(candidate): build a set command that remembers what it overwrote.
	panic("not implemented")
}

// History is an undo/redo timeline. The zero History is ready to use.
//
// It holds two stacks: commands that have been executed and not undone, and
// commands that have been undone and could be redone. Executing a fresh command
// makes the undone branch unreachable, exactly as an editor does: type something
// after undoing and the redo arrow greys out.
type History struct {
	done   []Command
	undone []Command
}

// Do executes c, pushes it onto the undo stack, and discards everything on the
// redo stack. A nil command is ignored entirely: it is not executed, not pushed,
// and it does not clear the redo stack.
//
// Examples:
//
//	h.Do(a); h.Undo(); h.Do(b)
//	h.CanRedo() => false   // a is no longer reachable
func (h *History) Do(c Command) {
	// TODO(candidate): execute, remember, and invalidate the redo branch.
	panic("not implemented")
}

// Undo reverses the newest command that has not been undone, moves it to the
// redo stack, and reports whether it undid anything.
//
// Examples:
//
//	h.Do(a); h.Undo() => true; h.Undo() => false
func (h *History) Undo() bool {
	// TODO(candidate): move the newest done command onto the redo stack.
	panic("not implemented")
}

// Redo re-executes the most recently undone command, moves it back onto the undo
// stack, and reports whether it redid anything.
//
// Examples:
//
//	h.Do(a); h.Undo(); h.Redo() => true; h.Redo() => false
func (h *History) Redo() bool {
	// TODO(candidate): move the newest undone command back onto the done stack.
	panic("not implemented")
}

// CanUndo reports whether Undo would do anything.
func (h *History) CanUndo() bool {
	// TODO(candidate): report whether the undo stack is non-empty.
	panic("not implemented")
}

// CanRedo reports whether Redo would do anything.
func (h *History) CanRedo() bool {
	// TODO(candidate): report whether the redo stack is non-empty.
	panic("not implemented")
}
