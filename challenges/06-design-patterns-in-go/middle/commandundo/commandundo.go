// Package commandundo — Gopher Workplace challenge.
package commandundo

// Editor is the receiver commands act on. The zero Editor is an empty document.
type Editor struct {
	Text string
}

// Command is a reversible request: Execute applies it, Undo reverses it.
// Undo is only ever called on a command that has been executed, and only once
// per execution.
type Command interface {
	Execute()
	Undo()
}

// NewAppend returns a command that appends s to the editor's text and, on undo,
// removes exactly what it appended.
//
// Examples:
//
//	ed := &Editor{Text: "ab"}
//	c := NewAppend(ed, "cd")
//	c.Execute()   // ed.Text == "abcd"
//	c.Undo()      // ed.Text == "ab"
func NewAppend(ed *Editor, s string) Command {
	// TODO(candidate): build a command that appends s and can reverse itself.
	panic("not implemented")
}

// NewUpper returns a command that upper-cases the whole text and, on undo,
// restores exactly the text that was there before it ran.
//
// Only ASCII letters change; everything else is left alone.
//
// Examples:
//
//	ed := &Editor{Text: "aB!"}
//	c := NewUpper(ed)
//	c.Execute()   // ed.Text == "AB!"
//	c.Undo()      // ed.Text == "aB!"
func NewUpper(ed *Editor) Command {
	// TODO(candidate): build a command that upper-cases and can reverse itself.
	panic("not implemented")
}

// History executes commands and remembers them so they can be undone in
// last-in-first-out order. The zero History is ready to use.
type History struct {
	done []Command
}

// Do executes c and pushes it onto the undo stack. A nil command is ignored and
// not pushed.
//
// Examples:
//
//	var h History
//	h.Do(NewAppend(ed, "a"))
//	h.Len() => 1
func (h *History) Do(c Command) {
	// TODO(candidate): execute c and remember it.
	panic("not implemented")
}

// Undo reverses the most recently executed command that has not been undone and
// reports whether it undid anything. With nothing left to undo it returns false
// and changes nothing.
//
// Examples:
//
//	h.Do(a); h.Do(b)
//	h.Undo() => true   // b is reversed
//	h.Undo() => true   // a is reversed
//	h.Undo() => false
func (h *History) Undo() bool {
	// TODO(candidate): pop the most recent command and reverse it.
	panic("not implemented")
}

// UndoAll reverses every remembered command, most recent first, and reports how
// many it reversed. The history is empty afterwards.
//
// Examples:
//
//	h.Do(a); h.Do(b); h.Do(c)
//	h.UndoAll() => 3   // c, then b, then a
func (h *History) UndoAll() int {
	// TODO(candidate): undo everything, newest first.
	panic("not implemented")
}

// Len reports how many commands can still be undone.
func (h *History) Len() int {
	// TODO(candidate): report the size of the undo stack.
	panic("not implemented")
}
